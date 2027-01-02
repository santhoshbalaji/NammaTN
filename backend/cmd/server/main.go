package main

import (
	"context"
	"errors"
	"log"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/jackc/pgx/v5/pgxpool"

	"nammatn/backend/internal/auth"
	"nammatn/backend/internal/budgetdata"
	"nammatn/backend/internal/budgetwatch"
	"nammatn/backend/internal/cagmki"
	"nammatn/backend/internal/cea"
	"nammatn/backend/internal/commitwatch"
	"nammatn/backend/internal/config"
	"nammatn/backend/internal/constituencydata"
	"nammatn/backend/internal/crypto"
	"nammatn/backend/internal/damdata"
	"nammatn/backend/internal/deptdata"
	"nammatn/backend/internal/districtdata"
	"nammatn/backend/internal/energysync"
	"nammatn/backend/internal/handler"
	"nammatn/backend/internal/hrmdata"
	"nammatn/backend/internal/httputil"
	"nammatn/backend/internal/industrysync"
	"nammatn/backend/internal/jobdata"
	"nammatn/backend/internal/livecontacts"
	"nammatn/backend/internal/metrics"
	"nammatn/backend/internal/push"
	"nammatn/backend/internal/ratelimit"
	"nammatn/backend/internal/storage"
	"nammatn/backend/internal/store"
	"nammatn/backend/internal/tngis"
	"nammatn/backend/internal/webpush"
	"nammatn/backend/internal/xsocial"
)

func main() {
	cfg := config.Load()

	// Structured logging: human-readable text in dev, JSON in production. Setting
	// the default also routes the stdlib log package output through this handler.
	logOpts := &slog.HandlerOptions{Level: slog.LevelInfo}
	var logger *slog.Logger
	if cfg.IsProduction() {
		logger = slog.New(slog.NewJSONHandler(os.Stdout, logOpts))
	} else {
		logger = slog.New(slog.NewTextHandler(os.Stdout, logOpts))
	}
	slog.SetDefault(logger)

	if err := cfg.Validate(); err != nil {
		log.Fatalf("config: %v", err)
	}
	if err := livecontacts.ConfigureWithheldPhones(cfg.WithheldPhoneKey); err != nil {
		if cfg.IsProduction() {
			log.Fatal(err)
		}
		log.Printf("WARNING: %v", err)
	} else {
		log.Println("withheld phones: key ok")
	}
	if cfg.UsesInsecureDefaults() {
		log.Println("WARNING: using insecure default JWT_SECRET/ADMIN_PASSWORD — set strong values and APP_ENV=production before deploying")
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if cfg.DatabaseURL == "" {
		log.Fatal("DATABASE_URL is required")
	}

	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("db pool: %v", err)
	}
	defer pool.Close()

	// Replica-safe rate limiting: when configured, all limiters share a Postgres
	// counter so the limit holds cluster-wide rather than per process.
	if cfg.RateLimitBackend == "postgres" {
		if err := ratelimit.UsePostgres(ctx, pool); err != nil {
			log.Fatalf("rate-limit postgres backend: %v", err)
		}
		log.Println("rate limiting: postgres backend (replica-safe)")
	}

	users := store.NewUserStore(pool)
	if err := users.EnsureSchema(ctx); err != nil {
		log.Fatalf("ensure user schema: %v", err)
	}
	if err := users.EnsureRoles(ctx); err != nil {
		log.Fatalf("ensure roles: %v", err)
	}

	adminHash, err := auth.HashPassword(cfg.AdminPassword)
	if err != nil {
		log.Fatalf("admin password hash: %v", err)
	}
	if err := users.SeedAdmin(ctx, cfg.AdminEmail, adminHash, "Administrator"); err != nil {
		log.Fatalf("seed admin: %v", err)
	}

	tokens := auth.NewTokenService(cfg.JWTSecret, cfg.AccessTokenTTL)
	authHandler := handler.NewAuthHandler(cfg, users, tokens)
	usersHandler := handler.NewUsersHandler(users)
	jurisdiction := store.NewJurisdictionStore(pool)
	// Seed the 38 base district rows on first boot (fresh DB volume). This must
	// run before districtProfiles.Seed(), which matches profiles to districts.id.
	if seeded, err := jurisdiction.IsSeeded(ctx); err != nil {
		log.Fatalf("check districts seeded: %v", err)
	} else if !seeded {
		if err := jurisdiction.SeedDistricts(ctx); err != nil {
			log.Printf("seed districts: %v", err)
		} else {
			log.Println("seeded 38 base districts")
		}
	}
	// Every boot: official Tamil district names (and taluk gaps) win over old seeds.
	if n, err := jurisdiction.ReconcileDistrictNames(ctx); err != nil {
		log.Printf("reconcile district names: %v", err)
	} else if n > 0 {
		log.Printf("reconciled %d district/taluk Tamil names", n)
	}
	if seeded, err := jurisdiction.IsRevenueDivisionSeeded(ctx); err != nil {
		log.Fatalf("check revenue_divisions seeded: %v", err)
	} else if !seeded {
		if err := jurisdiction.SeedRevenueDivisions(ctx); err != nil {
			log.Printf("seed revenue_divisions: %v", err)
		} else {
			log.Println("seeded 82 revenue divisions")
		}
	}
	if seeded, err := jurisdiction.IsTalukSeeded(ctx); err != nil {
		log.Fatalf("check taluks seeded: %v", err)
	} else if !seeded {
		if err := jurisdiction.SeedTaluks(ctx); err != nil {
			log.Printf("seed taluks: %v", err)
		} else {
			log.Println("seeded 302 taluks")
		}
	}
	if seeded, err := jurisdiction.IsVillageSeeded(ctx); err != nil {
		log.Fatalf("check villages seeded: %v", err)
	} else if !seeded {
		if err := jurisdiction.SeedVillages(ctx); err != nil {
			log.Printf("seed villages: %v", err)
		} else {
			log.Println("seeded 16155 villages")
		}
	}
	// Reconcile runs on every boot (the Seed* funcs above only run on an empty
	// table) so taluk/division corrections reach already-seeded volumes.
	if err := jurisdiction.ReconcileJurisdiction(ctx); err != nil {
		log.Printf("reconcile jurisdiction: %v", err)
	}
	jurisdictionHandler := handler.NewJurisdictionHandler(jurisdiction)
	government := store.NewGovernmentStore(pool)
	if err := government.EnsureSchema(ctx); err != nil {
		log.Fatalf("ensure government schema: %v", err)
	}
	// Seed/refresh the full Council of Ministers so the government directory is
	// complete even on databases first seeded before the roster existed. Runs before
	// the photo/contact backfills below so every minister is present to match.
	if n, err := government.EnsureOfficials(ctx, deptdata.Ministers()); err != nil {
		log.Printf("ensure officials: %v", err)
	} else if n > 0 {
		log.Printf("seeded/refreshed %d minister(s) in the directory", n)
	}
	governmentHandler := handler.NewGovernmentHandler(government)

	departments := store.NewDepartmentStore(pool)
	if err := departments.EnsureSchema(ctx); err != nil {
		log.Fatalf("ensure departments schema: %v", err)
	}
	if seeded, err := departments.IsSeeded(ctx); err != nil {
		log.Fatalf("check departments seeded: %v", err)
	} else if !seeded {
		if err := departments.Seed(ctx, deptdata.All()); err != nil {
			log.Printf("seed departments: %v", err)
		} else {
			log.Println("seeded departments")
		}
	}
	// Backfill departments added to the seed set since the DB was first seeded
	// (e.g. completing the 43-department secretariat), without re-seeding existing rows.
	if n, err := departments.EnsureDepartments(ctx, deptdata.All()); err != nil {
		log.Printf("ensure departments: %v", err)
	} else if n > 0 {
		log.Printf("backfilled %d new department(s)", n)
	}
	// Official Tamil names, on rows seeded before the column existed too.
	if n, err := departments.EnsureDepartmentNames(ctx, deptdata.All()); err != nil {
		log.Printf("ensure department Tamil names: %v", err)
	} else if n > 0 {
		log.Printf("set the Tamil name of %d department(s)", n)
	}
	// Backfill org trees (Minister + officer posts) for departments that have no
	// org_members yet — i.e. the rows EnsureDepartments inserted above. Departments
	// that already have a hierarchy (incl. synced officer names) are left untouched.
	if n, err := departments.EnsureDepartmentOrg(ctx, deptdata.All()); err != nil {
		log.Printf("ensure department org: %v", err)
	} else if n > 0 {
		log.Printf("backfilled org tree for %d department(s)", n)
	}
	// Heal databases that accumulated a duplicate org tree per department from a
	// historical double-seed (keeps the officer-bearing tree). Idempotent no-op
	// once clean; the guard in EnsureDepartmentOrg prevents recurrence.
	if n, err := departments.DedupeOrgTrees(ctx); err != nil {
		log.Printf("dedupe org trees: %v", err)
	} else if n > 0 {
		log.Printf("removed %d duplicate org-tree member(s)", n)
	}
	// X1 cross-department interlink layer (docs/nrd-hrm-departmental-portals.md
	// §3.1): a polymorphic table modelled on officer_assignments so one asset
	// (water body, road/port, river reach) can surface, correctly attributed,
	// in more than one department's portal. Schema only here — the curated
	// sand-mining regulator-link seed runs after water_assets exists (below).
	entityDepartmentLinks := store.NewEntityDepartmentLinkStore(pool)
	if err := entityDepartmentLinks.EnsureSchema(ctx); err != nil {
		log.Fatalf("ensure entity_department_links schema: %v", err)
	}
	// X2 workforce-ownership interlink (docs/nrd-hrm-departmental-portals.md
	// §3.2): AIS counts are derived live from officer_assignments (populated
	// further down once ais_officers/org_members exist); state/subordinate
	// cadre strength is a curated table, seeded only with sourced figures
	// (currently none — see curatedCadreStrengthSeed doc comment, §7).
	cadreStrength := store.NewDepartmentCadreStrengthStore(pool)
	if err := cadreStrength.EnsureSchema(ctx); err != nil {
		log.Fatalf("ensure department_cadre_strength schema: %v", err)
	}
	if n, err := cadreStrength.SeedCuratedCadreStrength(ctx); err != nil {
		log.Fatalf("seed department_cadre_strength: %v", err)
	} else if n > 0 {
		log.Printf("seeded %d curated cadre-strength row(s)", n)
	}
	// Real, sourced staff-strength figures (docs/nrd-hrm-departmental-portals.md
	// §7 — sourced + dated is allowed, unlike a fabricated number): the
	// committed hrmdata/staff_strength.json (currently 7 Forest Dept rows).
	// Idempotent — safe to re-run and refresh every boot.
	if n, err := cadreStrength.SeedFromStaffStrength(ctx, hrmdata.StaffStrength(), hrmdata.StaffStrengthSource(), hrmdata.StaffStrengthAsOf()); err != nil {
		log.Printf("seed staff strength: %v", err)
	} else if n > 0 {
		log.Printf("seeded %d staff-strength row(s) from hrmdata (%s, as of %s)", n, hrmdata.StaffStrengthSource(), hrmdata.StaffStrengthAsOf())
	}
	// X3 eligibility registry (docs/nrd-hrm-departmental-portals.md §3.2 item
	// 2): what recruitment method, feeder post, qualifying service and
	// eligibility it takes to hold a key post — curated only, seeded from named
	// TN Special Rules / TNPSC notifications (§7: never an invented figure).
	cadrePosts := store.NewCadrePostStore(pool)
	if err := cadrePosts.EnsureSchema(ctx); err != nil {
		log.Fatalf("ensure cadre_posts schema: %v", err)
	}
	if n, err := cadrePosts.SeedCuratedCadrePosts(ctx); err != nil {
		log.Fatalf("seed cadre_posts: %v", err)
	} else if n > 0 {
		log.Printf("seeded %d curated cadre-post row(s)", n)
	}
	cadrePostHandler := handler.NewCadrePostHandler(cadrePosts)
	departmentHandler := handler.NewDepartmentHandler(departments, entityDepartmentLinks, cadreStrength, cadrePosts)

	directory := store.NewDirectoryStore(pool)
	if err := directory.EnsureSchema(ctx); err != nil {
		log.Fatalf("ensure directory schema: %v", err)
	}

	aisOfficers := store.NewAISOfficerStore(pool)
	if err := aisOfficers.EnsureSchema(ctx); err != nil {
		log.Fatalf("ensure ais_officers schema: %v", err)
	}

	directoryHandler := handler.NewDirectoryHandler(departments, directory, aisOfficers)
	if seeded, err := aisOfficers.IsSeeded(ctx); err != nil {
		log.Fatalf("check ais_officers seeded: %v", err)
	} else if !seeded {
		if err := aisOfficers.Seed(ctx); err != nil {
			log.Printf("seed ais_officers: %v", err)
		} else {
			log.Println("seeded ais_officers")
		}
	}
	// Real AIS-officer postings (docs/nrd-hrm-departmental-portals.md §3.2/§7):
	// the committed hrmdata/ais_officers.json (currently 204 real IAS current
	// postings, department_slug already resolved). Idempotent (upsert by
	// name+service) — insert missing identities without overwriting live postings; this
	// is what makes DepartmentCadreStrengthStore.DerivedAISCounts real.
	if n, err := aisOfficers.SeedBaselineOfficers(ctx, hrmdata.IASOfficers()); err != nil {
		log.Printf("seed ais_officers from hrmdata: %v", err)
	} else if n > 0 {
		log.Printf("seeded %d AIS officer posting(s) from hrmdata (%s, as of %s)", n, hrmdata.AISOfficersSource(), hrmdata.AISOfficersAsOf())
	}
	aisOfficerHandler := handler.NewAISOfficerHandler(aisOfficers)
	hrmSyncHandler := handler.NewHRMSyncHandler(aisOfficers, cadreStrength)

	offices := store.NewOfficeStore(pool)
	if err := offices.EnsureSchema(ctx); err != nil {
		log.Fatalf("ensure offices schema: %v", err)
	}
	if seeded, err := offices.IsSeeded(ctx); err != nil {
		log.Fatalf("check offices seeded: %v", err)
	} else if !seeded {
		if summary, err := offices.Seed(ctx); err != nil {
			log.Printf("seed offices: %v", err)
		} else {
			log.Printf("seeded offices: %+v", summary)
		}
	}
	// Repair Collectorate rows seeded before NormalizeName reconciled the
	// Tiruvallur/Tiruvarur/Kanyakumari spellings. Idempotent, so it runs every
	// startup and is a no-op once all collectorates are linked.
	if n, err := offices.BackfillCollectorateDistricts(ctx); err != nil {
		log.Printf("backfill collectorate districts: %v", err)
	} else if n > 0 {
		log.Printf("backfilled %d collectorate office district links", n)
	}
	officeHandler := handler.NewOfficeHandler(offices)

	districtProfiles := store.NewDistrictProfileStore(pool)
	if err := districtProfiles.EnsureSchema(ctx); err != nil {
		log.Fatalf("ensure district_profiles schema: %v", err)
	}
	if seeded, err := districtProfiles.IsSeeded(ctx); err != nil {
		log.Fatalf("check district_profiles seeded: %v", err)
	} else if !seeded {
		if res, err := districtProfiles.Seed(ctx, districtdata.All()); err != nil {
			log.Printf("seed district_profiles: %v", err)
		} else {
			log.Printf("seeded district_profiles: %d matched", res.Matched)
			if len(res.Unmatched) > 0 {
				log.Printf("district_profiles UNMATCHED (no districts row): %v", res.Unmatched)
			}
		}
	}
	districtProfileHandler := handler.NewDistrictProfileHandler(districtProfiles)

	constituencies := store.NewConstituencyStore(pool)
	if err := constituencies.EnsureSchema(ctx); err != nil {
		log.Fatalf("ensure constituencies schema: %v", err)
	}
	if seeded, err := constituencies.IsSeeded(ctx); err != nil {
		log.Fatalf("check constituencies seeded: %v", err)
	} else if !seeded {
		if res, err := constituencies.Seed(ctx, constituencydata.AssemblyConstituencies(), constituencydata.ParliamentaryConstituencies()); err != nil {
			log.Printf("seed constituencies: %v", err)
		} else {
			log.Printf("seeded constituencies: %d assembly, %d parliamentary", res.Assembly, res.Parliamentary)
			if len(res.ACUnmatched) > 0 {
				log.Printf("constituencies AC UNMATCHED (no district): %v", res.ACUnmatched)
			}
		}
	}
	// Prefill MLA names for the sitting ministers (idempotent; never overwrites a sync).
	if n, err := constituencies.PrefillMLAsFromMinisters(ctx); err != nil {
		log.Printf("prefill MLAs from ministers: %v", err)
	} else if n > 0 {
		log.Printf("prefilled %d MLA names from ministers", n)
	}
	constituencyHandler := handler.NewConstituencyHandler(constituencies, government)
	constituencyPortalHandler := handler.NewConstituencyPortalHandler(constituencies)

	issues := store.NewIssueStore(pool)
	if err := issues.EnsureSchema(ctx); err != nil {
		log.Fatalf("ensure issues schema: %v", err)
	}
	// Field-level encryption at rest for the most sensitive issue data. Inert
	// (pass-through) unless DATA_ENCRYPTION_KEY is set.
	if cipher, err := crypto.New(cfg.DataEncryptionKey); err != nil {
		log.Fatalf("init data encryption: %v", err)
	} else {
		issues.SetCipher(cipher)
		if cipher.Enabled() {
			log.Println("security: field-level encryption at rest enabled")
		}
	}
	if n, err := issues.SeedCategories(ctx); err != nil {
		log.Printf("seed issue categories: %v", err)
	} else {
		log.Printf("issue categories ready: %d", n)
	}

	// Privacy-preserving visitor counter: counts unique visits via a salted,
	// daily-rotating one-way digest — no IP, user agent, or cookie is stored.
	visits := store.NewVisitStore(pool)
	if err := visits.EnsureSchema(ctx); err != nil {
		log.Fatalf("ensure visits schema: %v", err)
	}
	visitHandler := handler.NewVisitHandler(visits)

	var uploader storage.Uploader = storage.Disabled()
	if cfg.Storage.Enabled() {
		s3c, err := storage.NewS3Client(
			cfg.Storage.Endpoint,
			cfg.Storage.ExternalEndpoint,
			cfg.Storage.Bucket,
			cfg.Storage.Region,
			cfg.Storage.AccessKey,
			cfg.Storage.SecretKey,
			cfg.Storage.PublicBase,
		)
		if err != nil {
			log.Fatalf("storage: %v", err)
		}
		uploader = s3c
		log.Printf("storage: s3-compatible at %s (bucket: %s)", cfg.Storage.Endpoint, cfg.Storage.Bucket)

		if cfg.Storage.ProvisionBuckets {
			bctx, cancel := context.WithTimeout(ctx, 15*time.Second)
			err := s3c.EnsurePublicBucket(bctx, cfg.Storage.ProvisionReplacePolicy)
			cancel()
			if err != nil {
				if cfg.IsProduction() || errors.Is(err, storage.ErrPublicBucketPolicyConflict) {
					log.Fatalf("storage: provision public upload bucket: %v", err)
				}
				slog.Error("storage: could not provision public upload bucket", "err", err)
			}
		}

		// Photos of hidden reports live in a second, non-public bucket.
		if cfg.Storage.PublicBase != "" {
			pm, err := storage.NewS3PrivateMedia(cfg.Storage.Endpoint, cfg.Storage.ExternalEndpoint,
				cfg.Storage.Bucket, cfg.Storage.Bucket+"-private", cfg.Storage.Region,
				cfg.Storage.AccessKey, cfg.Storage.SecretKey, cfg.Storage.PublicBase)
			if err != nil {
				log.Fatalf("storage: private media: %v", err)
			}
			if cfg.Storage.ProvisionBuckets {
				bctx, cancel := context.WithTimeout(ctx, 15*time.Second)
				err = pm.EnsureBucket(bctx)
				cancel()
			}
			if err != nil {
				if cfg.IsProduction() {
					log.Fatalf("storage: provision private media bucket: %v", err)
				}
				slog.Error("storage: private bucket unavailable; hidden-report photos stay in the public bucket", "err", err)
			} else {
				store.SetPrivateMedia(pm)
				go runIssueMediaReconcile(ctx, issues)
			}
		}
	}
	uploadHandler := handler.NewUploadHandler(uploader)

	progress := store.NewProgressStore(pool)
	if err := progress.EnsureSchema(ctx); err != nil {
		log.Fatalf("ensure progress schema: %v", err)
	}
	if err := progress.EnsureCommitmentBudgetSchema(ctx); err != nil {
		log.Fatalf("ensure commitment budget schema: %v", err)
	}
	if seeded, err := progress.IsSeeded(ctx); err != nil {
		log.Fatalf("check progress seeded: %v", err)
	} else if !seeded {
		if err := progress.Seed(ctx); err != nil {
			log.Printf("seed progress: %v", err)
		} else {
			log.Println("seeded progress")
		}
	}
	if err := progress.EnsureEvidenceSchema(ctx); err != nil {
		log.Fatalf("ensure commitment evidence schema: %v", err)
	}
	if err := progress.EnsureWatchSchema(ctx); err != nil {
		log.Fatalf("ensure commitment watch schema: %v", err)
	}
	if err := commitwatch.RegisterSources(ctx, progress); err != nil {
		log.Printf("register commitment watch sources: %v", err)
	}
	if err := progress.EnsureBudgetWatchSchema(ctx); err != nil {
		log.Fatalf("ensure budget watch schema: %v", err)
	}
	if n, err := progress.SeedAnnouncementEvidence(ctx); err != nil {
		log.Printf("seed announcement evidence: %v", err)
	} else if n > 0 {
		log.Printf("announcement evidence: %d reviewed document(s) written", n)
	}
	if n, err := progress.SeedCommitmentEvidence(ctx); err != nil {
		log.Printf("seed commitment evidence: %v", err)
	} else if n > 0 {
		log.Printf("commitment evidence: %d reviewed document(s) written", n)
	}
	if summary, err := progress.ReconcileProgressIntegrity(ctx); err != nil {
		log.Printf("reconcile commitment delivery integrity: %v", err)
	} else if summary.RemovedAchievements+summary.RemovedCommitments+summary.ResetStatuses > 0 {
		log.Printf("commitment delivery integrity: removed %d unsupported achievement(s), removed %d illustrative commitment(s), reset %d unsupported status claim(s)",
			summary.RemovedAchievements, summary.RemovedCommitments, summary.ResetStatuses)
	}
	progressHandler := handler.NewProgressHandler(progress)
	issueHandler := handler.NewIssueHandler(issues, users, progress)
	// Server-side constituency-portal scoping on issue creation (host → seat).
	issueHandler.SetConstituencyStore(constituencies)

	// Citizen engagement: in-app notifications, reputation/badges, follow + me-too.
	notifications := store.NewNotificationStore(pool)
	if err := notifications.EnsureSchema(ctx); err != nil {
		log.Fatalf("ensure notifications schema: %v", err)
	}
	reputation := store.NewReputationStore(pool)
	if err := reputation.EnsureSchema(ctx); err != nil {
		log.Fatalf("ensure reputation schema: %v", err)
	}
	if err := issues.EnsureEngagementSchema(ctx); err != nil {
		log.Fatalf("ensure engagement schema: %v", err)
	}
	issues.SetEngagement(notifications, reputation)
	engagementHandler := handler.NewEngagementHandler(issues, notifications, reputation)

	// Consolidated native-app home feed: one round-trip composing near-pulse,
	// recent issues, the viewer's own open reports, leaderboard, top issue
	// types, representatives, and the module registry (see internal/handler/home.go).
	homeHandler := handler.NewHomeHandler(issues, users, reputation, constituencies)

	// Browser alerts use the site's own key, kept with the "My Area" tables.
	areas := store.NewAreaStore(pool)
	if err := areas.EnsureSchema(ctx); err != nil {
		log.Fatalf("ensure areas schema: %v", err)
	}
	pushKey, err := areas.PushKey(ctx)
	if err != nil {
		log.Fatalf("web push key: %v", err)
	}
	webPush := webpush.NewClient(pushKey)

	// Push device registry + fan-out: a newly created in-app notification is also
	// delivered to the recipient's devices. Browsers always work; APNs and FCM
	// need credentials.
	devices := store.NewDeviceStore(pool)
	if err := devices.EnsureSchema(ctx); err != nil {
		log.Fatalf("ensure devices schema: %v", err)
	}
	pushDispatcher := buildPushDispatcher(cfg.Push, push.NewWeb(webPush))
	notifications.SetPush(devices, pushDispatcher)
	// Live unread-badge fan-out over SSE (replaces per-client polling). The store
	// pings the hub when a new notification lands; the hub pushes the fresh count
	// to that user's open /notifications/stream connections.
	notificationHub := handler.NewNotificationHub()
	notifications.SetPublish(notificationHub.Publish)
	engagementHandler.SetNotificationHub(notificationHub)
	// Heal the denormalized unread counters, then start the async fan-out queue +
	// durable push workers. Close() drains them on shutdown.
	if err := notifications.ReconcileCounters(ctx); err != nil {
		log.Printf("notify: reconcile counters: %v", err)
	}
	notifications.Start()
	deviceHandler := handler.NewDeviceHandler(devices)
	appConfigHandler := handler.NewAppConfigHandler(cfg.App)
	openDataHandler := handler.NewOpenDataHandler(issues)
	productFeedback := store.NewProductFeedbackStore(pool)
	if err := productFeedback.EnsureSchema(ctx); err != nil {
		log.Fatalf("ensure product feedback schema: %v", err)
	}
	productFeedbackHandler := handler.NewProductFeedbackHandler(
		productFeedback, notifications, cfg.App.FeatureFlags["productFeedback"],
	)

	// Admin-access audit log: every privileged mutation is appended here for
	// accountability (a baseline for official adoption).
	auditStore := store.NewAuditStore(pool)
	if err := auditStore.EnsureSchema(ctx); err != nil {
		log.Fatalf("ensure audit schema: %v", err)
	}
	auditHandler := handler.NewAuditHandler(auditStore)
	// DPDP data-principal rights: export + self-service erasure.
	dataRightsHandler := handler.NewDataRightsHandler(pool, users)
	// Operational metrics (Prometheus exposition at /metrics).
	metricsRegistry := metrics.New()

	// Government personnel ("officials") — admin-provisioned, scoped to a
	// department/office; they comment only on issues in their jurisdiction.
	officials := store.NewOfficialStore(pool)
	if err := officials.EnsureSchema(ctx); err != nil {
		log.Fatalf("ensure officials schema: %v", err)
	}
	officialHandler := handler.NewOfficialHandler(officials, issues, departments)
	// H2 (docs/nrd-hrm-departmental-portals.md §6.2, G10): AIS roster + officer↔
	// post mapping writes move from admin-only to an in-handler hr-management
	// assignment guard, mirroring MineralAssetHandler/HRMHandler.
	aisOfficerHandler.AttachOfficials(officials)
	// Org-structure editing (add/edit/delete/reparent posts + department-lead
	// officer mapping): AttachDepartments lets canManageAssignment resolve an
	// org_member target's owning department to authorize a department-lead.
	aisOfficerHandler.AttachDepartments(departments)
	// Full org-structure editing on the department page (docs/nrd-hrm-
	// departmental-portals.md §6.2): admin, a department LEAD, or an
	// hr-management official may add/edit/delete/reparent posts.
	departmentOrgHandler := handler.NewDepartmentOrgHandler(departments, officials)

	// Right-to-Service workflow on grievances (service status + SLA + escalation),
	// running alongside the community verification.
	serviceStore := store.NewServiceStore(pool)
	if err := serviceStore.EnsureSchema(ctx); err != nil {
		log.Fatalf("ensure service schema: %v", err)
	}
	serviceHandler := handler.NewServiceHandler(serviceStore, officials, notifications)
	// BulkStatus (POST /official/issues/bulk-status) drives the same SetStatus +
	// notification path as the single-issue route, so both surfaces stay identical.
	officialHandler.SetServiceHandler(serviceHandler)

	// Elected representatives (MLA / MP) — admin links a user to a constituency.
	representatives := store.NewRepresentativeStore(pool)
	if err := representatives.EnsureSchema(ctx); err != nil {
		log.Fatalf("ensure representatives schema: %v", err)
	}
	representativeHandler := handler.NewRepresentativeHandler(representatives, issues)

	spatial := store.NewSpatialStore(pool)
	if err := spatial.EnsureSchema(ctx); err != nil {
		log.Fatalf("ensure spatial schema: %v", err)
	}

	// Industries & Investment Observatory — a source-backed district economy,
	// MoU/project-stage and industrial-land register. Its reviewed starter
	// snapshots make fresh installs useful offline (a snapshot never overwrites
	// newer data). SIPCOT land and UDYAM counts refresh daily; MoUs are never
	// auto-published.
	industries := store.NewIndustryStore(pool)
	if err := industries.EnsureSchema(ctx); err != nil {
		log.Fatalf("ensure industries schema: %v", err)
	}
	if err := industries.SeedReferenceData(ctx); err != nil {
		log.Printf("seed industries reference data: %v", err)
	}
	go func() {
		timer := time.NewTimer(5 * time.Minute)
		defer timer.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-timer.C:
			}
			// A failure keeps the last good register and is retried tomorrow.
			if res, err := industrysync.SyncSIPCOT(ctx, industries, "scheduled"); err != nil {
				log.Printf("refresh SIPCOT land register: %v", err)
			} else {
				log.Printf("refreshed SIPCOT land register: %d parks", res.Written)
			}
			if key := os.Getenv("DATA_GOV_IN_API_KEY"); key != "" {
				if _, err := industrysync.SyncUDYAM(ctx, industries, key, "scheduled"); err != nil {
					log.Printf("refresh UDYAM district counts: %v", err)
				} else {
					log.Println("refreshed UDYAM district counts")
				}
			}
			timer.Reset(24 * time.Hour)
		}
	}()
	industryHandler := handler.NewIndustryHandler(industries)
	// Derive revenue-division polygons as the union of each division's taluks, so
	// the Division level is spatially exactly its taluks (mirrors the dissolved
	// static /geo/tn-divisions.geojson the map renders). Gated to run once and
	// backgrounded — the statewide union is ~20s and must not block boot.
	go func() {
		if n, err := spatial.DeriveDivisionGeom(context.Background()); err != nil {
			log.Printf("derive division geom: %v", err)
		} else if n > 0 {
			log.Printf("derived geometry for %d revenue division(s) from taluks", n)
		}
	}()
	tngisHandler := handler.NewTNGISHandler(spatial, offices)

	// Align AC numbers with the official ECI/TNGIS codes and re-attach boundary
	// geometry to the corrected rows (existing volumes were seeded with a legacy
	// surrogate numbering that mislabelled every constituency). Must run before the
	// issue backfill below so issues resolve to the correct AC. No-op once aligned.
	if n, err := constituencies.ReconcileACNumbers(ctx, constituencydata.AssemblyConstituencies()); err != nil {
		log.Printf("reconcile AC numbers: %v", err)
	} else if n > 0 {
		log.Printf("reconciled %d assembly constituency number(s) to official ECI codes", n)
	}

	// Derive URL slugs (e.g. "perambur") so per-constituency portals resolve at
	// {slug}.nammatn.in. Idempotent; no-op once every AC has its slug.
	if n, err := constituencies.BackfillSlugs(ctx); err != nil {
		log.Printf("backfill AC slugs: %v", err)
	} else if n > 0 {
		log.Printf("backfilled %d assembly constituency slug(s)", n)
	}

	// Clean the community/importer-sourced facility names that surface on the
	// public map layers (shouted, lowercased, double-spaced, a few misspellings)
	// and merge exact duplicates. Both are idempotent, so a fresh OSM/Places
	// re-sync is cleaned again on the next boot instead of drifting back.
	facilities := store.NewFacilityStore(pool)
	// One-time repair of rows an earlier locality pass rewrote too eagerly
	// (dropping a Tamil name / apostrophe). No-op once applied.
	if n, err := facilities.RepairFacilityNames(ctx); err != nil {
		log.Printf("repair facility names: %v", err)
	} else if n > 0 {
		log.Printf("restored %d over-written facility name(s)", n)
	}
	if p, h, err := facilities.NormalizeFacilityNames(ctx); err != nil {
		log.Printf("normalize facility names: %v", err)
	} else if p+h > 0 {
		log.Printf("normalized %d police-station and %d hospital name(s)", p, h)
	}
	// Type-only names ("Police Station", "Government Hospital") get the finest
	// containing locality appended so the map can tell them apart. Runs before the
	// dedupe so two co-located generics collapse under their new shared name.
	if p, h, err := facilities.AppendFacilityLocality(ctx); err != nil {
		log.Printf("append facility locality: %v", err)
	} else if p+h > 0 {
		log.Printf("localised %d police-station and %d hospital name(s)", p, h)
	}
	if n, err := facilities.DedupeFacilities(ctx); err != nil {
		log.Printf("dedupe facilities: %v", err)
	} else if n > 0 {
		log.Printf("merged %d duplicate facility row(s)", n)
	}

	// Rebuild street-accurate urban AC boundaries from previously-synced corporation
	// wards (no-op on a fresh DB until a TNGIS ward sync has run). Idempotent; keeps
	// geom_detailed in step with the ward table on every boot.
	if n, err := spatial.ReconcileDetailedACBoundaries(ctx); err != nil {
		log.Printf("reconcile detailed AC boundaries: %v", err)
	} else if n > 0 {
		log.Printf("detailed (ward-dissolved) boundaries on %d urban assembly constituencies", n)
	}

	// Fill geom_detailed from the bundled offline snapshot for hosts that can't reach
	// TNGIS to dissolve wards live (the prod VPS is firewalled from the GeoServer, so
	// the reconcile above no-ops there). Non-destructive — only fills seats still NULL,
	// so a live ward dissolve (local/dev) always wins.
	if n, err := spatial.ImportDetailedBoundarySnapshot(ctx); err != nil {
		log.Printf("import detailed AC boundary snapshot: %v", err)
	} else if n > 0 {
		log.Printf("imported %d detailed AC boundaries from offline snapshot", n)
	}

	// Apply official vacancies and attach official MLA photos (Legislative
	// Assembly roster, committed under public/mla-photos/{ac_number}.jpg). Runs
	// after the AC renumber so ac_number is the official ECI code the files use.
	// Idempotent and self-correcting; no-op once every seat matches the roster.
	if n, err := constituencies.ReconcileOfficialMLAs(ctx); err != nil {
		log.Printf("reconcile official MLA roster: %v", err)
	} else if n > 0 {
		log.Printf("reconciled %d official MLA vacancy/photo update(s)", n)
	}
	if n, err := government.BackfillMinisterPhotos(ctx); err != nil {
		log.Printf("backfill minister photos: %v", err)
	} else if n > 0 {
		log.Printf("attached/updated %d minister photo(s)", n)
	}
	// Official phone numbers / emails are never stored: pages fetch them live
	// from the government source (internal/livecontacts). Clear any copies left
	// by earlier seeds, snapshots or syncs. Idempotent; a no-op once clean.
	if n, err := store.ClearStoredOfficialContacts(ctx, pool); err != nil {
		log.Printf("clear stored official contacts: %v", err)
	} else if n > 0 {
		log.Printf("cleared stored contact details from %d official record(s)", n)
	}

	// Self-heal issues that lack an assembly constituency (legacy rows created
	// before the AC became mandatory) by point-in-polygon against the AC
	// boundaries. Runs after spatial schema is ensured so the geom columns exist;
	// no-op once every issue has an AC.
	if n, err := issues.BackfillAC(ctx); err != nil {
		log.Printf("backfill issue assembly constituencies: %v", err)
	} else if n > 0 {
		log.Printf("backfilled assembly constituency for %d issue(s)", n)
	}

	// Police units & officers are populated from the live police.tn.gov.in
	// directory via the admin "Sync Police officers" action (no static seed).
	police := store.NewPoliceStore(pool)
	if err := police.EnsureSchema(ctx); err != nil {
		log.Fatalf("ensure police schema: %v", err)
	}
	// Police stations are a first-class, mappable entity seeded from the bundled
	// OpenStreetMap snapshot (the only open source pairing names with coordinates).
	// Seeding is non-fatal so a bad snapshot never blocks boot.
	if seeded, err := police.StationsSeeded(ctx); err != nil {
		log.Printf("check police stations seeded: %v", err)
	} else if !seeded {
		if n, err := police.SeedStations(ctx); err != nil {
			log.Printf("seed police stations: %v", err)
		} else {
			log.Printf("seeded %d police stations from OSM snapshot", n)
		}
	}
	// Resolve each station's taluk/district/unit from TNGIS boundary geometry. Runs
	// every boot: a no-op until boundaries are synced, then self-heals incrementally.
	if jr, err := police.ResolveStationJurisdiction(ctx); err != nil {
		log.Printf("resolve police station jurisdiction: %v", err)
	} else if jr.Updated > 0 || jr.FallbackResolved > 0 {
		log.Printf("resolved jurisdiction for %d police stations (spatial), %d (centroid fallback); %d unresolved",
			jr.Updated, jr.FallbackResolved, jr.Unresolved)
	}
	// The official organisational structure (Police Policy Note, Home Department):
	// loaded from the embedded curated dataset every boot, then live offices and
	// stations are linked to it. Non-fatal: the directory works without it.
	if err := police.EnsureStructureSchema(ctx); err != nil {
		log.Fatalf("ensure police structure schema: %v", err)
	}
	// The portal lists a second, near-empty organisation under the same name for
	// a few districts; keep it traceable but show one office per real unit.
	if n, err := police.HideDuplicateUnits(ctx); err != nil {
		log.Printf("hide duplicate police offices: %v", err)
	} else if n > 0 {
		log.Printf("police: %d duplicate portal offices hidden behind their main office", n)
	}
	if n, err := police.LoadStructure(ctx); err != nil {
		log.Printf("load police structure: %v", err)
	} else if _, err := police.ReconcileOfficerStations(ctx); err != nil {
		log.Printf("link police officers to stations: %v", err)
	} else if mr, err := police.ApplyStructureMapping(ctx); err != nil {
		log.Printf("map police structure: %v", err)
	} else {
		log.Printf("police structure: %d units; offices mapped %d/%d; stations mapped %d/%d (official list IDs %d) %v; %d double stations merged",
			n, mr.OfficesMapped, mr.OfficesTotal, mr.StationsMapped, mr.StationsTotal, mr.OfficialMatched, mr.ByMethod, mr.StationsMerged)
	}
	// One live-contacts service (and cache) for the contact endpoints and the
	// police roster sync, which reads the same public Contact Us pages.
	liveContacts := livecontacts.New()
	policeHandler := handler.NewPoliceHandler(police, aisOfficers).WithPublicRoster(liveContacts)

	// PWD / WRD water-asset registry (dams, reservoirs, tanks) — populated from
	// the TNGIS WFS via the admin "Sync water assets" action or cmd/synctngis.
	// Boot only ensures schema and re-runs the (cheap, self-healing) spatial join.
	waterAssets := store.NewWaterAssetStore(pool)
	if err := waterAssets.EnsureSchema(ctx); err != nil {
		log.Fatalf("ensure water assets schema: %v", err)
	}
	if seeded, err := waterAssets.AssetsSeeded(ctx); err != nil {
		log.Printf("check water assets seeded: %v", err)
	} else if seeded {
		if jr, err := waterAssets.ResolveWaterAssetJurisdiction(ctx); err != nil {
			log.Printf("resolve water asset jurisdiction: %v", err)
		} else {
			log.Printf("resolved jurisdiction for %d water assets (spatial), %d (centroid fallback); %d unresolved",
				jr.Updated, jr.FallbackResolved, jr.Unresolved)
		}
	}
	waterAssetHandler := handler.NewWaterAssetHandler(waterAssets)
	waterAssetHandler.AttachOfficials(officials)

	// Urban local bodies (City Corporations / Municipalities / Town Panchayats) —
	// the authorities that execute civic work. Boot seeds the 25 corporations
	// (idempotent) and re-runs the cheap spatial jurisdiction backfill. Boundary
	// polygons + the ~148 municipalities arrive from the TNGIS ULB layer via
	// cmd/synctngis (prod VPS is firewalled from TNGIS, so it ships with corp
	// centroids and upgrades to polygons when a sync runs from a reachable host).
	localBodies := store.NewLocalBodyStore(pool)
	if err := localBodies.EnsureSchema(ctx); err != nil {
		log.Fatalf("ensure local bodies schema: %v", err)
	}
	jurisdictionHandler.AttachLocalBodies(localBodies)
	// "Who runs my ward now?" — councillors, officers in charge, village panchayats.
	wards := store.NewWardStore(pool)
	if err := wards.EnsureSchema(ctx); err != nil {
		log.Fatalf("ensure wards schema: %v", err)
	}
	wardHandler := handler.NewWardHandler(wards)

	// Dam levels, read from the Government's daily report.
	dams := store.NewDamStore(pool)
	if err := dams.EnsureSchema(ctx); err != nil {
		log.Fatalf("ensure dam levels schema: %v", err)
	}
	go damdata.Sync(ctx, dams)
	damHandler := handler.NewDamHandler(dams)

	// Government jobs, read from the recruiting offices' own pages.
	jobs := store.NewJobStore(pool)
	if err := jobs.EnsureSchema(ctx); err != nil {
		log.Fatalf("ensure jobs schema: %v", err)
	}
	go jobdata.Sync(ctx, jobs)
	jobHandler := handler.NewJobHandler(jobs)

	// "My Area": what is new in a district, following one, and the evening alert.
	areaHandler := handler.NewAreaHandler(areas, damHandler, webPush)
	areaHandler.SetJobs(jobs)
	go areaHandler.RunAlerts(ctx)
	if n, err := localBodies.SeedCorporations(ctx); err != nil {
		log.Printf("seed corporations: %v", err)
	} else {
		log.Printf("seeded/refreshed %d city corporations", n)
	}
	if resolved, err := localBodies.ResolveLocalBodyJurisdiction(ctx); err != nil {
		log.Printf("resolve local body jurisdiction: %v", err)
	} else if resolved > 0 {
		log.Printf("resolved district for %d local bodies (spatial)", resolved)
	}
	// Ward jurisdiction layer: import the embedded TNGIS ward snapshot (649 ULB
	// outlines + 3,000+ ward polygons — the prod VPS can't reach TNGIS to fetch
	// them live), then tag issues with their containing ward / executing local
	// body. Backgrounded: the one-time import + statewide point-in-polygon
	// backfills take tens of seconds and must not block boot. The import is
	// gated (skipped once loaded); the backfills are idempotent self-healers.
	go func() {
		bg := context.Background()
		if done, err := localBodies.WardSnapshotImported(bg); err != nil {
			log.Printf("check ward snapshot: %v", err)
			return
		} else if !done {
			if matched, inserted, wardsN, err := localBodies.ImportWardSnapshot(bg); err != nil {
				log.Printf("import ward snapshot: %v", err)
				return
			} else {
				log.Printf("imported ward snapshot: %d ULBs matched, %d inserted, %d wards", matched, inserted, wardsN)
			}
			if resolved, err := localBodies.ResolveLocalBodyJurisdiction(bg); err != nil {
				log.Printf("resolve local body jurisdiction (post ward import): %v", err)
			} else if resolved > 0 {
				log.Printf("resolved district for %d local bodies (post ward import)", resolved)
			}
		}
		if n, err := issues.BackfillWards(bg); err != nil {
			log.Printf("backfill issue wards: %v", err)
		} else if n > 0 {
			log.Printf("backfilled ward for %d issue(s)", n)
		}
		if n, err := issues.BackfillLocalBodies(bg); err != nil {
			log.Printf("backfill issue local bodies: %v", err)
		} else if n > 0 {
			log.Printf("backfilled executing local body for %d issue(s)", n)
		}
		if err := wards.Reconcile(bg); err != nil {
			log.Printf("reconcile wards: %v", err)
		}
	}()

	// Curated X1 interlink seed: tag every water asset on a known sand-mining
	// river basin with a 'regulator' link to Natural Resources (idempotent,
	// cheap — runs every boot like the minor-port seed below).
	if n, err := entityDepartmentLinks.SeedSandMiningRegulatorLinks(ctx); err != nil {
		log.Printf("seed sand-mining regulator links: %v", err)
	} else if n > 0 {
		log.Printf("seeded %d curated sand-mining regulator link(s) (Natural Resources)", n)
	}

	// Highways & Minor Ports asset registry: division jurisdictions from TNGIS
	// (admin sync) + the TN Maritime Board government-port seed (every boot,
	// idempotent, 6 rows).
	roadAssets := store.NewRoadAssetStore(pool)
	if err := roadAssets.EnsureSchema(ctx); err != nil {
		log.Fatalf("ensure road assets schema: %v", err)
	}
	if n, err := roadAssets.SeedMinorPorts(ctx); err != nil {
		log.Printf("seed minor ports: %v", err)
	} else if n > 0 {
		if jr, err := roadAssets.ResolveRoadAssetJurisdiction(ctx); err != nil {
			log.Printf("resolve road asset jurisdiction: %v", err)
		} else {
			log.Printf("seeded %d minor ports; road-asset jurisdiction: %d spatial, %d fallback, %d unresolved",
				n, jr.Updated, jr.FallbackResolved, jr.Unresolved)
		}
	}
	roadAssetHandler := handler.NewRoadAssetHandler(roadAssets)

	// Natural Resources mineral-asset registry (N2, docs/nrd-hrm-departmental-
	// portals.md §8): quarries/leases/DMF works. No TNGIS geology/mining layer
	// exists (verified §10.2), so rows come only from officials in the portal.
	// Boot ensures schema and hides the sample rows older builds seeded.
	mineralAssets := store.NewMineralAssetStore(pool)
	if err := mineralAssets.EnsureSchema(ctx); err != nil {
		log.Fatalf("ensure mineral assets schema: %v", err)
	}
	if n, err := mineralAssets.RetireSampleMineralAssets(ctx); err != nil {
		log.Printf("retire sample mineral assets: %v", err)
	} else if n > 0 {
		log.Printf("hid %d sample mineral assets", n)
	}
	mineralAssetHandler := handler.NewMineralAssetHandler(mineralAssets)
	mineralAssetHandler.AttachOfficials(officials)

	// Energy Department registry: power substations (grid infrastructure) +
	// generation stations (the state's power-source mix) + statewide grid KPI
	// snapshots. Boot ensures schema and seeds the curated major-station backbone
	// when empty (installed_mw is nameplate, resync-proof). Substations are
	// populated on demand via the admin TNGIS resync endpoint (like water/road
	// assets) — no external call is made at boot; jurisdiction self-heals here
	// when the table already has rows.
	energyStore := store.NewEnergyStore(pool)
	if err := energyStore.EnsureSchema(ctx); err != nil {
		log.Fatalf("ensure energy schema: %v", err)
	}
	// Official power statistics: reviewed snapshots are seeded every boot, then
	// the automated feeds (Grid-India daily supply, CEA monthly capacity)
	// refresh 5 minutes after start and every 6 hours — Grid-India posts the
	// previous day's report around midday IST. A failed fetch keeps the last
	// good values and is recorded on the source.
	if err := energyStore.SeedEnergyStats(ctx); err != nil {
		log.Printf("seed energy statistics: %v", err)
	}
	go func() {
		timer := time.NewTimer(5 * time.Minute)
		defer timer.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-timer.C:
			}
			energysync.SyncAll(ctx, energyStore)
			timer.Reset(6 * time.Hour)
		}
	}()
	// Commitment watcher: read the press-release and Gazette listings 10
	// minutes after start and then daily; matching documents go to the staff
	// review queue (never straight to the public page).
	go func() {
		timer := time.NewTimer(10 * time.Minute)
		defer timer.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-timer.C:
			}
			commitwatch.Run(ctx, progress, time.Now())
			timer.Reset(24 * time.Hour)
		}
	}()
	if n, err := energyStore.SeedGenerationStations(ctx); err != nil {
		log.Printf("seed generation stations: %v", err)
	} else if n > 0 {
		log.Printf("seeded %d generation stations", n)
	}
	// Import the CEA power-station list (embedded) as the authoritative
	// generation register, superseding the curated seed. Uses the bundled
	// dataset at boot; the admin action can pull a live CSV via CEA_STATIONS_URL.
	if inputs, err := cea.LoadStations(ctx, ""); err != nil {
		log.Printf("load CEA stations: %v", err)
	} else if imported, retired, err := energyStore.ImportCEAGeneration(ctx, inputs); err != nil {
		log.Printf("import CEA stations: %v", err)
	} else {
		log.Printf("imported %d CEA generation stations (retired %d curated)", imported, retired)
	}
	if seeded, err := energyStore.SubstationsSeeded(ctx); err != nil {
		log.Printf("check substations seeded: %v", err)
	} else if seeded {
		// Already populated (e.g. a prior live TNGIS sync) — just refresh jurisdiction.
		if jr, err := energyStore.ResolveSubstationJurisdiction(ctx); err != nil {
			log.Printf("resolve substation jurisdiction: %v", err)
		} else {
			log.Printf("substation jurisdiction: %d spatial, %d fallback, %d unresolved",
				jr.Updated, jr.FallbackResolved, jr.Unresolved)
		}
	} else {
		// Empty registry — import the bundled offline snapshot so a deployment
		// that cannot reach the TNGIS GeoServer still has the substation network.
		if res, err := tngis.NewEnergySyncer(energyStore).ImportSubstationSnapshot(ctx); err != nil {
			log.Printf("import substation snapshot: %v", err)
		} else {
			log.Printf("imported %d substations from bundled snapshot (%d deactivated)", res.Substations, res.Deactivated)
		}
	}
	energyHandler := handler.NewEnergyHandler(energyStore)
	energyHandler.AttachOfficials(officials)

	// H1 HRM cross-department consolidation (docs/nrd-hrm-departmental-
	// portals.md §3.2 item 3, §6.2): the consolidated cadre-strength matrix
	// across every department, gated in-handler on an hr-management
	// assignment (or admin) — no new JWT role.
	hrmHandler := handler.NewHRMHandler(cadreStrength, officials)

	// Display-only GIS layers (river/channel lines from TNGIS).
	riverSegments := store.NewRiverSegmentStore(pool)
	if err := riverSegments.EnsureSchema(ctx); err != nil {
		log.Fatalf("ensure river segments schema: %v", err)
	}
	geoLayerHandler := handler.NewGeoLayerHandler(riverSegments)

	// Police officer enrolment — admin-provisioned, scoped to a station/unit/wing.
	policeAssignments := store.NewPoliceAssignmentStore(pool)
	if err := policeAssignments.EnsureSchema(ctx); err != nil {
		log.Fatalf("ensure police_assignments schema: %v", err)
	}
	policeAssignmentHandler := handler.NewPoliceAssignmentHandler(policeAssignments)
	policeDeskHandler := handler.NewPoliceDeskHandler(policeAssignments, issues)

	// Phase 3: Police action track audit log table.
	policeActionLog := store.NewPoliceActionLogStore(pool)
	if err := policeActionLog.EnsureSchema(ctx); err != nil {
		log.Fatalf("ensure police_action_log schema: %v", err)
	}
	policeActionHandler := handler.NewPoliceActionHandler(policeAssignments, issues)

	// Delegated provisioning — state-scope police officers can create/list/revoke
	// station/unit/wing assignments from within the police portal (no admin role needed).
	policePortalHandler := handler.NewPolicePortalHandler(policeAssignments, users)

	// Delegated provisioning for the generic departments — a state-level department
	// lead can create/list/revoke district-scoped staff for their own department,
	// without needing the platform 'admin' role.
	departmentPortalHandler := handler.NewDepartmentPortalHandler(officials, users)

	// Hospitals directory (facilities & staff).
	hospitals := store.NewHospitalStore(pool)
	if err := hospitals.EnsureSchema(ctx); err != nil {
		log.Fatalf("ensure hospital schema: %v", err)
	}
	// Real hospitals come from TNGIS + the reviewed importer. The old demo seed
	// (invented beds/phones) leaked into production; remove those rows each boot.
	if n, err := hospitals.RemoveDemoHospitals(ctx); err != nil {
		log.Printf("remove demo hospitals: %v", err)
	} else if n > 0 {
		log.Printf("removed %d demo hospitals", n)
	}
	if n, err := hospitals.ScrubAdoptedDemoHospitals(ctx); err != nil {
		log.Printf("scrub adopted demo hospitals: %v", err)
	} else if n > 0 {
		log.Printf("cleared invented details from %d adopted demo hospital(s)", n)
	}
	hospitalHandler := handler.NewHospitalHandler(hospitals, users, issues)

	// Phase 4: generic /portal/* workspace — the same rich analytics
	// /official/* has always served an official, portalscope-gated so a police
	// or health-tier user can reach the equivalent scoped payload through one
	// shared surface. Needs officials/policeAssignments/hospitals, so it is
	// constructed here (after all three exist).
	portalHandler := handler.NewPortalHandler(issues, officials, policeAssignments, hospitals, departments)

	// Wire the collaborators Reassign needs to authorize an in-scope department
	// official, police officer, or health-tier actor — done here (rather than at
	// issueHandler's own construction above) since officials/policeAssignments/
	// hospitalHandler don't exist yet at that point.
	issueHandler.SetReassignScopes(officials, policeAssignments, hospitalHandler)
	// Likewise, let the Right-to-Service status track recognize an in-scope
	// health-tier actor (not just a department official or admin).
	serviceHandler.SetHealthScope(hospitalHandler)
	// Let an in-scope police officer drive the canonical service track too (Phase 3);
	// the police extensions (FIR/audit/women-safety/timeline) are applied inside.
	serviceHandler.SetPoliceScope(policeAssignments, issues)

	// Government schemes directory — seeded from the annual Budget Citizen's Guide.
	schemes := store.NewSchemeStore(pool)
	if err := schemes.EnsureSchema(ctx); err != nil {
		log.Fatalf("ensure schemes schema: %v", err)
	}
	if err := schemes.EnsureSchemes(ctx); err != nil {
		log.Printf("ensure schemes: %v", err)
	}
	schemeHandler := handler.NewSchemeHandler(schemes)

	// Heritage layer — curated monuments, temples, forts, archaeological and
	// natural sites as a public GIS layer. Code-managed reference data (like
	// district profiles): upserted by slug on every boot so catalog edits ship
	// with a deploy, then re-linked to canonical district rows.
	heritage := store.NewHeritageStore(pool)
	if err := heritage.EnsureSchema(ctx); err != nil {
		log.Fatalf("ensure heritage schema: %v", err)
	}
	if err := heritage.SeedReconcile(ctx); err != nil {
		log.Printf("seed heritage sites: %v", err)
	}
	heritageHandler := handler.NewHeritageHandler(heritage, issues, visits)

	// Commitment status summary (builds on the progress/commitments store).
	announcementsHandler := handler.NewAnnouncementsHandler(progress)
	commitmentWatchHandler := handler.NewCommitmentWatchHandler(progress)

	// Budget watcher: look for next year's budget documents on the official
	// sites and tell the admins (/admin/budget-rollover). It ingests nothing.
	// The scheduled poll is opt-in; "check now" works either way.
	budgetWatcher := budgetwatch.New(progress, notifications)
	if err := budgetWatcher.RegisterSources(ctx); err != nil {
		log.Printf("register budget watch sources: %v", err)
	}
	if cfg.BudgetWatchEnabled {
		go func() {
			timer := time.NewTimer(12 * time.Minute)
			defer timer.Stop()
			for {
				select {
				case <-ctx.Done():
					return
				case <-timer.C:
				}
				budgetWatcher.Run(ctx)
				timer.Reset(budgetwatch.Interval(time.Now()))
			}
		}()
	}
	budgetWatchHandler := handler.NewBudgetWatchHandler(progress, budgetWatcher, cfg.BudgetWatchEnabled)

	// Weekly officer refresh: re-read who holds which post from the official
	// public pages and record what changed (/admin/officer-updates).
	officerRefreshStore := store.NewOfficerRefreshStore(pool)
	if err := officerRefreshStore.EnsureSchema(ctx); err != nil {
		log.Fatalf("ensure officer refresh schema: %v", err)
	}
	officerRefresher := handler.NewOfficerRefresher(policeHandler, directoryHandler, officerRefreshStore)
	go officerRefresher.Schedule(ctx)

	// State budget — consolidated public dashboard (Total outlay, Revenue, State
	// loan, Expenditure) with each department's live actuals maintained by its
	// officials. State aggregates + department allocations are authoritative public
	// Budget-Estimate data, so they are seeded unconditionally.
	budget := store.NewBudgetStore(pool)
	if err := budget.EnsureSchema(ctx); err != nil {
		log.Fatalf("ensure budget schema: %v", err)
	}
	if seeded, err := budget.IsSeeded(ctx); err != nil {
		log.Fatalf("check budget seeded: %v", err)
	} else if !seeded {
		if err := budget.Seed(ctx); err != nil {
			log.Printf("seed budget: %v", err)
		} else {
			log.Println("seeded legacy state budget (2025-26)")
		}
	}
	// Seed/refresh the consolidated fiscal position from the official annual
	// budget documents (including the Revised Budget 2026-27) plus the PSU
	// opening debt attributed by the June 2026 White Paper.
	if err := budget.EnsureWhitePaperBaseline(ctx); err != nil {
		log.Printf("ensure white-paper baseline: %v", err)
	}
	// Prefill every department's allocation from the 2025-26 budget (Demands for
	// Grants), idempotently, so the whole department roll-up has a realistic budget.
	if n, err := budget.EnsureBudgetAllocations(ctx); err != nil {
		log.Printf("ensure budget allocations: %v", err)
	} else if n > 0 {
		log.Printf("prefilled %d department allocation(s) from the 2025-26 budget", n)
	}
	// Multi-year fiscal trajectory (2019-20 → 2026-27): CAG actuals + Budget RE/BE.
	// Schema + seed are idempotent (ON CONFLICT DO UPDATE) so they run every boot.
	if err := budget.EnsureTrendSchema(ctx); err != nil {
		log.Printf("ensure budget_trend schema: %v", err)
	}
	if err := budget.EnsureTrend(ctx); err != nil {
		log.Printf("ensure budget trend: %v", err)
	}
	budgetHandler := handler.NewBudgetHandler(budget, officials)
	// Source-linked RBE/IBE demand, announcement, works and delivery layer.
	// Kept separate from the live department ledger so catalogued source values
	// never masquerade as reported expenditure actuals.
	budgetTransparency := store.NewBudgetTransparencyStore(pool)
	if err := budgetTransparency.EnsureSchema(ctx); err != nil {
		log.Fatalf("ensure budget transparency schema: %v", err)
	}
	if err := budgetTransparency.Seed(ctx); err != nil {
		log.Printf("seed budget transparency: %v", err)
	}
	budgetTransparencyHandler := handler.NewBudgetTransparencyHandler(budgetTransparency, budget)
	// Per-department money page (/departments/:slug/budget): allocation, demands,
	// announcements, schemes and the official documents that cover it.
	// Policy Note tables: imported as pending candidates; public only after a
	// staff member checks each against the PDF page (/admin/policy-notes).
	policyNotes := store.NewPolicyNoteStore(pool)
	if err := policyNotes.EnsureSchema(ctx); err != nil {
		log.Fatalf("ensure policy note schema: %v", err)
	}
	if cs, err := budgetdata.PolicyNoteCandidates(); err != nil {
		log.Printf("policy note candidates: %v", err)
	} else if added, resubmitted, err := policyNotes.ImportCandidates(ctx, cs); err != nil {
		log.Printf("import policy note candidates: %v", err)
	} else if added+resubmitted > 0 {
		log.Printf("policy note review queue: %d new table(s), %d changed table(s) back to pending", added, resubmitted)
	}
	policyNoteHandler := handler.NewPolicyNoteHandler(policyNotes)
	// Budget announcements drafted from a budget speech: imported as pending
	// candidates; public only after a staff member checks each against the
	// speech page (/admin/budget-announcements). 2026-27 stays seeded in code.
	announcementQueue := store.NewAnnouncementCandidateStore(pool)
	if err := announcementQueue.EnsureSchema(ctx); err != nil {
		log.Fatalf("ensure announcement candidate schema: %v", err)
	}
	if cs, err := budgetdata.AnnouncementCandidates(); err != nil {
		log.Printf("budget announcement candidates: %v", err)
	} else if added, resubmitted, err := announcementQueue.ImportCandidates(ctx, cs); err != nil {
		log.Printf("import budget announcement candidates: %v", err)
	} else if added+resubmitted > 0 {
		log.Printf("budget announcement review queue: %d new, %d changed back to pending", added, resubmitted)
	}
	announcementCandidateHandler := handler.NewAnnouncementCandidateHandler(announcementQueue)
	departmentBudgetHandler := handler.NewDepartmentBudgetHandler(departments, budget, budgetTransparency, schemes, policyNotes)
	// CAG Monthly Key Indicators — the only official in-year receipts/spending
	// series. Checked daily; a new month is ingested only after it parses and
	// reconciles, so a changed or broken PDF never overwrites good data.
	go func() {
		fetcher := cagmki.NewFetcher()
		timer := time.NewTimer(3 * time.Minute)
		defer timer.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-timer.C:
			}
			if n, err := budgetTransparency.RefreshMonthlyActuals(ctx, fetcher); err != nil {
				log.Printf("refresh CAG monthly actuals: %v", err)
			} else if n > 0 {
				log.Printf("loaded %d new CAG monthly report(s)", n)
			}
			timer.Reset(24 * time.Hour)
		}
	}()
	openDataHandler.SetBudgetTransparency(budgetTransparency)
	// Explicit, source-reviewed links across commitments, budget announcements
	// and schemes. These links preserve the three source records and are never
	// used to aggregate their financial values.
	deliveryRelationships := store.NewDeliveryRelationshipStore(pool)
	if err := deliveryRelationships.EnsureSchema(ctx); err != nil {
		log.Fatalf("ensure delivery relationships schema: %v", err)
	}
	if err := deliveryRelationships.SeedReviewedRelationships(ctx); err != nil {
		log.Printf("seed reviewed delivery relationships: %v", err)
	}
	deliveryRelationshipHandler := handler.NewDeliveryRelationshipHandler(deliveryRelationships)
	// Restricted CM / ministers governance dashboard (deeper budget + SLA insights).
	cmHandler := handler.NewCMHandler(budget, serviceStore)

	// Makkal Arangam — citizen ideas (proposals) + government consultations.
	participationStore := store.NewParticipationStore(pool)
	participationStore.SetMilestones(store.PetitionMilestones{
		District:  cfg.Petition.MilestonesDistrict,
		Statewide: cfg.Petition.MilestonesStatewide,
	})
	participationStore.SetNewAccountWindow(time.Duration(cfg.Petition.NewAccountHours) * time.Hour)
	participationStore.SetQuotas(store.PetitionQuotas{
		CreatePerDay:         cfg.Petition.CreatePerDay,
		CreatePerWeek:        cfg.Petition.CreatePerWeek,
		SignPer10Min:         cfg.Petition.SignPer10Min,
		SignPerDay:           cfg.Petition.SignPerDay,
		SignPerDayNewAccount: cfg.Petition.SignPerDayNewAccount,
	})
	participationStore.SetNotifier(notifications)
	if err := participationStore.EnsureSchema(ctx); err != nil {
		log.Fatalf("ensure participation schema: %v", err)
	}
	participationHandler := handler.NewParticipationHandler(participationStore, officials)
	participationHandler.SetIssueStore(issues)

	// Apply reviewed government reference data atomically once per dated version.
	// Later live syncs and manual edits survive restarts.
	if applied, err := store.ApplyReviewedReferenceRefresh(ctx, pool); err != nil {
		log.Printf("reviewed reference refresh rolled back; existing data retained: %v", err)
	} else if applied {
		log.Println("applied reviewed government reference snapshot 2026-10-13")
		if _, err := police.ResolveStationJurisdiction(ctx); err != nil {
			log.Printf("resolve refreshed police locations: %v", err)
		}
		if _, err := waterAssets.ResolveWaterAssetJurisdiction(ctx); err != nil {
			log.Printf("resolve refreshed reservoirs: %v", err)
		}
		if _, err := roadAssets.ResolveRoadAssetJurisdiction(ctx); err != nil {
			log.Printf("resolve refreshed highways divisions: %v", err)
		}
		if _, err := energyStore.ResolveSubstationJurisdiction(ctx); err != nil {
			log.Printf("resolve refreshed substations: %v", err)
		}
		if _, err := constituencies.ReconcileOfficialMLAs(ctx); err != nil {
			log.Printf("reconcile verified MLA photos: %v", err)
		}
		if _, err := police.ReconcileOfficerStations(ctx); err != nil {
			log.Printf("relink refreshed police officers: %v", err)
		} else if _, err := police.ApplyStructureMapping(ctx); err != nil {
			log.Printf("re-map police structure: %v", err)
		}
		if _, err := government.BackfillMinisterPhotos(ctx); err != nil {
			log.Printf("refresh minister photos: %v", err)
		}
	}

	if applied, err := store.ApplyRemainingReferenceRefresh(ctx, pool); err != nil {
		log.Printf("remaining reference refresh rolled back; existing data retained: %v", err)
	} else if applied {
		log.Println("applied remaining officer and Parliament reference snapshot 2026-10-13")
	}

	// Reviewed 15 November 2026 people-data changes (compare-and-set on top of
	// the October versions; see docs/data-refresh/2026-11-change-list.md).
	if applied, err := store.ApplyNovemberReferenceRefresh(ctx, pool); err != nil {
		log.Printf("November reference refresh rolled back; existing data retained: %v", err)
	} else if applied {
		log.Println("applied reviewed reference snapshot 2026-11-15")
		if _, err := police.ReconcileOfficerStations(ctx); err != nil {
			log.Printf("relink refreshed police officers: %v", err)
		}
	}

	// Department posts: replace the names an earlier fuzzy match had guessed
	// with the holders the official directories list for exactly that post.
	if applied, err := store.ApplyDepartmentPosts(ctx, pool); err != nil {
		log.Printf("department posts not corrected; existing data retained: %v", err)
	} else if applied {
		log.Println("applied reviewed department posts")
		if _, err := aisOfficers.ReconcileFromPosts(ctx); err != nil {
			log.Printf("relink officers to corrected posts: %v", err)
		}
	}

	// Hospitals: official sources only. Once, remove what the retired Google
	// Maps import left (facilities, phones, addresses) and re-pick each
	// district's headquarters hospital from the official records. After the
	// reviewed snapshots above, which import the official TNGIS facilities.
	if res, err := hospitals.ApplyOfficialSourcesOnce(ctx); err != nil {
		log.Printf("hospitals official-sources clean-up: %v (will retry next boot)", err)
	} else if res != nil {
		log.Printf("hospitals now official sources only: %+v", *res)
	}
	// Once: re-add official facilities whose source link had been lost (so the
	// clean-up above removed them) and re-pick the headquarters hospitals.
	if res, err := hospitals.RestoreOfficialFacilitiesOnce(ctx); err != nil {
		log.Printf("restore official hospitals: %v (will retry next boot)", err)
	} else if res != nil {
		log.Printf("restored official hospitals: %+v", *res)
	}

	// Station officers the portal records as DGP/ADGP/IGP/DIG (source data error)
	// would otherwise appear as "State leadership". Idempotent; runs every boot.
	if n, err := police.CorrectImplausibleRanks(ctx); err != nil {
		log.Printf("correct implausible police ranks: %v", err)
	} else if n > 0 {
		log.Printf("corrected %d implausible police ranks", n)
	}
	// Reference refreshes above may re-insert portal offices; re-apply the rule.
	if _, err := police.HideDuplicateUnits(ctx); err != nil {
		log.Printf("hide duplicate police offices: %v", err)
	}

	// UGC safeguards (App Store Guideline 1.2 / Play UGC policy): citizens flag
	// objectionable content and block abusive users.
	moderationStore := store.NewModerationStore(pool)
	if err := moderationStore.EnsureSchema(ctx); err != nil {
		log.Fatalf("ensure moderation schema: %v", err)
	}
	moderationHandler := handler.NewModerationHandler(moderationStore, issues, participationStore)

	// Once: tidy the posts that were on Makkal Arangam before it became a
	// petition board (merge duplicates, hide the unsuitable, set places). After
	// the participation, moderation and notification schemas it writes to.
	if res, err := participationStore.ApplyPetitionCleanupOnce(ctx, store.PetitionCleanup20261216); err != nil {
		log.Printf("petition clean-up: %v (will retry next boot)", err)
	} else if res != nil {
		log.Printf("petition clean-up: %s", res)
	}

	// Citizen-posted X accountability: NammaTN never posts to X; citizens post
	// from their own accounts via X's composer with pre-filled official tags,
	// then paste the link back (checked through X's public oEmbed endpoint).
	oembed := xsocial.NewOEmbed()
	if ep := os.Getenv("X_OEMBED_ENDPOINT"); ep != "" && !cfg.IsProduction() {
		// Local end-to-end testing against a mock oEmbed server (never in production).
		oembed.Endpoint = ep
		log.Printf("social: using mock oEmbed endpoint %s", ep)
	}
	socialStore := store.NewSocialStore(pool, socialPublicBase(), oembed, notifications)
	if err := socialStore.EnsureSchema(ctx); err != nil {
		log.Fatalf("social schema: %v", err)
	}
	if _, err := socialStore.SeedSocialDirectory(ctx); err != nil {
		log.Fatalf("social directory seed: %v", err)
	}
	// Numbers withheld at their holder's request
	// are removed from stored agency records, including admin-edited ones.
	if n, err := store.ScrubWithheldContacts(ctx, pool); err != nil {
		log.Println("scrub withheld contact numbers failed")
	} else if n > 0 {
		log.Printf("removed withheld contact numbers from %d agency record(s)", n)
	}
	// Police roster: once, rebuild it from the portal's public Contact Us pages
	// only, dropping officers an older build took from the DigiGov feed. After
	// the reference snapshots above, which write police units. Backgrounded:
	// ~95 fetches to police.tn.gov.in.
	go func() {
		bg, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
		defer cancel()
		if summary, err := policeHandler.RebuildRosterFromPublicPagesOnce(bg); err != nil {
			log.Printf("police roster from public pages: %v (will retry next boot)", err)
		} else if summary != nil {
			log.Printf("police roster rebuilt from public pages: %v", summary)
		}
		// Pages of offices removed before redirects were recorded: 301 them
		// to the office that covers them (after the rebuild, which creates it).
		if n, err := policeHandler.SeedLegacyOfficeRedirects(bg); err != nil {
			log.Printf("police office redirects: %v (will retry next boot)", err)
		} else if n > 0 {
			log.Printf("police office redirects: %d removed office page(s) now redirect", n)
		}
	}()

	if n, err := socialStore.SeedResearchedOfficialHandles(ctx); err != nil {
		log.Fatalf("official X handle seed: %v", err)
	} else if n > 0 {
		log.Printf("official X handles: %d researched records imported", n)
	}
	if p, ok := uploader.(storage.PublicURLer); ok && uploader.Enabled() {
		socialStore.SetMediaURL(p.PublicURL)
	}
	socialHandler := handler.NewSocialHandler(socialStore, participationStore)
	socialDone := make(chan struct{})
	go func() { defer close(socialDone); socialStore.RunReminders(ctx) }()

	// Department-scoped writes (announcements/commitments) by a department's own users.
	deptHandler := handler.NewDeptHandler(progress, officials)

	// Crime & safety insights — admin-only, aggregate-only analytics over the
	// confidential issue categories.
	insightsHandler := handler.NewInsightsHandler(issues)
	publicDashboards := store.NewPublicDashboardStore(pool)
	publicDashboardHandler := handler.NewPublicDashboardHandler(publicDashboards)

	locationStore := store.NewLocationStore(pool)
	profileHandler := handler.NewProfileHandler(users, locationStore)

	sitemapHandler := handler.NewSitemapHandler(pool, districtProfiles, publicDashboards)
	sitemapHandler.SetDams(dams)
	seoHeadHandler := handler.NewSEOHeadHandler(store.NewSEOStore(pool), publicDashboards, constituencies)
	seoHeadHandler.SetBudget(budget, budgetTransparency)
	seoHeadHandler.SetDams(dams)
	seoHeadHandler.SetJobs(jobs)

	r := buildRouter(routerDeps{
		cfg:                  cfg,
		logger:               logger,
		pool:                 pool,
		tokens:               tokens,
		sitemap:              sitemapHandler,
		seoHead:              seoHeadHandler,
		social:               socialHandler,
		auth:                 authHandler,
		users:                usersHandler,
		issue:                issueHandler,
		engagement:           engagementHandler,
		official:             officialHandler,
		portal:               portalHandler,
		service:              serviceHandler,
		representative:       representativeHandler,
		aisOfficer:           aisOfficerHandler,
		upload:               uploadHandler,
		profile:              profileHandler,
		department:           departmentHandler,
		departmentOrg:        departmentOrgHandler,
		cadrePost:            cadrePostHandler,
		districtProfile:      districtProfileHandler,
		constituency:         constituencyHandler,
		constituencyPortal:   constituencyPortalHandler,
		tngis:                tngisHandler,
		industry:             industryHandler,
		waterAsset:           waterAssetHandler,
		roadAsset:            roadAssetHandler,
		mineralAsset:         mineralAssetHandler,
		energy:               energyHandler,
		hrm:                  hrmHandler,
		hrmSync:              hrmSyncHandler,
		geoLayer:             geoLayerHandler,
		progress:             progressHandler,
		jurisdiction:         jurisdictionHandler,
		office:               officeHandler,
		government:           governmentHandler,
		directory:            directoryHandler,
		visit:                visitHandler,
		police:               policeHandler,
		liveContacts:         liveContacts,
		policeAssignment:     policeAssignmentHandler,
		policeDesk:           policeDeskHandler,
		policeAction:         policeActionHandler,
		policePortal:         policePortalHandler,
		departmentPortal:     departmentPortalHandler,
		hospital:             hospitalHandler,
		announcements:        announcementsHandler,
		commitmentWatch:      commitmentWatchHandler,
		budgetWatch:          budgetWatchHandler,
		officerRefresh:       officerRefresher,
		deliveryRelationship: deliveryRelationshipHandler,
		budget:               budgetHandler,
		budgetTransparency:   budgetTransparencyHandler,
		departmentBudget:     departmentBudgetHandler,
		policyNote:           policyNoteHandler,
		annDraft:             announcementCandidateHandler,
		cm:                   cmHandler,
		participation:        participationHandler,
		dept:                 deptHandler,
		insights:             insightsHandler,
		publicDashboard:      publicDashboardHandler,
		device:               deviceHandler,
		appConfig:            appConfigHandler,
		feedback:             productFeedbackHandler,
		openData:             openDataHandler,
		audit:                auditHandler,
		auditStore:           auditStore,
		dataRights:           dataRightsHandler,
		moderation:           moderationHandler,
		metrics:              metricsRegistry,
		scheme:               schemeHandler,
		heritage:             heritageHandler,
		wards:                wardHandler,
		dams:                 damHandler,
		jobs:                 jobHandler,
		areas:                areaHandler,
		home:                 homeHandler,
	})

	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
	}()

	log.Printf("listening on %s", cfg.Addr)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("server: %v", err)
	}
	// Drain the async notification fan-out + push workers before exiting.
	notifications.Close()
	<-socialDone
}

// buildPushDispatcher assembles the APNs + FCM senders from config. A missing
// credential yields a disabled (no-op) sender for that transport; a malformed
// credential is logged and treated as disabled rather than crashing the server,
// so a bad key never takes the whole API down.
func buildPushDispatcher(cfg config.PushConfig, web push.Sender) *push.Dispatcher {
	apns, err := push.NewAPNs(push.APNsConfig{
		KeyP8:      cfg.APNsKeyP8,
		KeyID:      cfg.APNsKeyID,
		TeamID:     cfg.APNsTeamID,
		Topic:      cfg.APNsTopic,
		Production: cfg.APNsProduction,
	})
	if err != nil {
		log.Printf("push: APNs disabled: %v", err)
	}
	fcm, err := push.NewFCM(push.FCMConfig{
		ServiceAccountJSON: cfg.FCMServiceAccount,
		ProjectID:          cfg.FCMProjectID,
	})
	if err != nil {
		log.Printf("push: FCM disabled: %v", err)
	}
	log.Printf("push: browsers on, APNs %t, FCM %t", apns != nil && apns.Enabled(), fcm != nil && fcm.Enabled())
	return push.NewDispatcher(apns, fcm, web)
}

// requestLogger emits one structured log line per request — at Error level for 5xx
// so server failures stand out — including the chi request id for correlation.
// visitorAddress sets RemoteAddr to the visitor's address from X-Real-IP, which
// nginx always overwrites. chi's RealIP is not used: it prefers True-Client-IP,
// which a caller can send themselves to get a fresh rate limit on each request.
func visitorAddress(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if ip := net.ParseIP(r.Header.Get("X-Real-IP")); ip != nil {
			r.RemoteAddr = ip.String()
		}
		next.ServeHTTP(w, r)
	})
}

func requestLogger(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
			start := time.Now()
			next.ServeHTTP(ww, r)
			level := slog.LevelInfo
			if ww.Status() >= 500 {
				level = slog.LevelError
			}
			logger.Log(r.Context(), level, "request",
				"method", r.Method,
				"path", r.URL.Path,
				"status", ww.Status(),
				"bytes", ww.BytesWritten(),
				"duration_ms", time.Since(start).Milliseconds(),
				"request_id", middleware.GetReqID(r.Context()),
			)
		})
	}
}

const maxRequestBodyBytes = 1 << 20 // 1 MiB

// limitRequestBody caps request bodies to guard against memory-exhaustion DoS.
// Sync handlers fetch large *external* payloads (HTTP responses), so this
// request-side limit does not affect them.
// accountKey keys a per-account rate limit by the signed-in user's id (from the
// verified JWT, so it must run after auth.Authenticate); "" falls back to the IP.
func accountKey(r *http.Request) string {
	if c, ok := auth.ClaimsFromContext(r.Context()); ok && c.UserID != "" {
		return "user:" + c.UserID
	}
	return ""
}

func limitRequestBody(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, maxRequestBodyBytes)
		next.ServeHTTP(w, r)
	})
}

// secureHeaders sets defensive HTTP response headers. HSTS is emitted only in
// production so that local development is not pinned to HTTPS.
func secureHeaders(cfg config.Config) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			h := w.Header()
			h.Set("X-Content-Type-Options", "nosniff")
			h.Set("X-Frame-Options", "DENY")
			h.Set("Referrer-Policy", "no-referrer")
			if cfg.IsProduction() {
				h.Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
			}
			next.ServeHTTP(w, r)
		})
	}
}

// routerDeps carries everything buildRouter needs. Extracted from main so the
// full route tree can be constructed and walked in tests (route-vs-OpenAPI drift
// check) without a database or live server.
type routerDeps struct {
	liveContacts         *livecontacts.Service
	cfg                  config.Config
	logger               *slog.Logger
	pool                 *pgxpool.Pool
	tokens               *auth.TokenService
	sitemap              *handler.SitemapHandler
	seoHead              *handler.SEOHeadHandler
	social               *handler.SocialHandler
	auth                 *handler.AuthHandler
	users                *handler.UsersHandler
	issue                *handler.IssueHandler
	engagement           *handler.EngagementHandler
	official             *handler.OfficialHandler
	portal               *handler.PortalHandler
	service              *handler.ServiceHandler
	representative       *handler.RepresentativeHandler
	aisOfficer           *handler.AISOfficerHandler
	upload               *handler.UploadHandler
	profile              *handler.ProfileHandler
	department           *handler.DepartmentHandler
	departmentOrg        *handler.DepartmentOrgHandler
	cadrePost            *handler.CadrePostHandler
	districtProfile      *handler.DistrictProfileHandler
	constituency         *handler.ConstituencyHandler
	constituencyPortal   *handler.ConstituencyPortalHandler
	tngis                *handler.TNGISHandler
	industry             *handler.IndustryHandler
	waterAsset           *handler.WaterAssetHandler
	roadAsset            *handler.RoadAssetHandler
	mineralAsset         *handler.MineralAssetHandler
	energy               *handler.EnergyHandler
	hrm                  *handler.HRMHandler
	hrmSync              *handler.HRMSyncHandler
	geoLayer             *handler.GeoLayerHandler
	progress             *handler.ProgressHandler
	jurisdiction         *handler.JurisdictionHandler
	office               *handler.OfficeHandler
	government           *handler.GovernmentHandler
	directory            *handler.DirectoryHandler
	visit                *handler.VisitHandler
	police               *handler.PoliceHandler
	policeAssignment     *handler.PoliceAssignmentHandler
	policeDesk           *handler.PoliceDeskHandler
	policeAction         *handler.PoliceActionHandler
	policePortal         *handler.PolicePortalHandler
	departmentPortal     *handler.DepartmentPortalHandler
	hospital             *handler.HospitalHandler
	announcements        *handler.AnnouncementsHandler
	commitmentWatch      *handler.CommitmentWatchHandler
	budgetWatch          *handler.BudgetWatchHandler
	officerRefresh       *handler.OfficerRefresher
	deliveryRelationship *handler.DeliveryRelationshipHandler
	budget               *handler.BudgetHandler
	budgetTransparency   *handler.BudgetTransparencyHandler
	departmentBudget     *handler.DepartmentBudgetHandler
	policyNote           *handler.PolicyNoteHandler
	annDraft             *handler.AnnouncementCandidateHandler
	cm                   *handler.CMHandler
	participation        *handler.ParticipationHandler
	dept                 *handler.DeptHandler
	insights             *handler.InsightsHandler
	publicDashboard      *handler.PublicDashboardHandler
	device               *handler.DeviceHandler
	appConfig            *handler.AppConfigHandler
	feedback             *handler.ProductFeedbackHandler
	openData             *handler.OpenDataHandler
	audit                *handler.AuditHandler
	auditStore           *store.AuditStore
	dataRights           *handler.DataRightsHandler
	moderation           *handler.ModerationHandler
	metrics              *metrics.Registry
	scheme               *handler.SchemeHandler
	heritage             *handler.HeritageHandler
	wards                *handler.WardHandler
	dams                 *handler.DamHandler
	jobs                 *handler.JobHandler
	areas                *handler.AreaHandler
	home                 *handler.HomeHandler
}

// buildRouter wires every middleware and route. It is the single source of truth
// for the HTTP surface; TestRoutesMatchOpenAPISpec walks it to enforce the spec.
func buildRouter(deps routerDeps) *chi.Mux {
	cfg := deps.cfg
	logger := deps.logger
	pool := deps.pool
	tokens := deps.tokens
	authHandler := deps.auth
	usersHandler := deps.users
	issueHandler := deps.issue
	engagementHandler := deps.engagement
	homeHandler := deps.home
	officialHandler := deps.official
	portalHandler := deps.portal
	serviceHandler := deps.service
	representativeHandler := deps.representative
	aisOfficerHandler := deps.aisOfficer
	uploadHandler := deps.upload
	profileHandler := deps.profile
	departmentHandler := deps.department
	departmentOrgHandler := deps.departmentOrg
	cadrePostHandler := deps.cadrePost
	districtProfileHandler := deps.districtProfile
	constituencyHandler := deps.constituency
	constituencyPortalHandler := deps.constituencyPortal
	tngisHandler := deps.tngis
	industryHandler := deps.industry
	waterAssetHandler := deps.waterAsset
	roadAssetHandler := deps.roadAsset
	mineralAssetHandler := deps.mineralAsset
	energyHandler := deps.energy
	hrmHandler := deps.hrm
	hrmSyncHandler := deps.hrmSync
	geoLayerHandler := deps.geoLayer
	progressHandler := deps.progress
	jurisdictionHandler := deps.jurisdiction
	officeHandler := deps.office
	governmentHandler := deps.government
	directoryHandler := deps.directory
	// Official phone numbers / emails, fetched live from the government source
	// and cached in memory only (never stored).
	liveContactsHandler := handler.NewLiveContactsHandler(store.NewLiveContactRefStore(pool), deps.liveContacts)
	visitHandler := deps.visit
	policeHandler := deps.police
	policeAssignmentHandler := deps.policeAssignment
	policeDeskHandler := deps.policeDesk
	policeActionHandler := deps.policeAction
	policePortalHandler := deps.policePortal
	departmentPortalHandler := deps.departmentPortal
	hospitalHandler := deps.hospital
	announcementsHandler := deps.announcements
	commitmentWatchHandler := deps.commitmentWatch
	budgetWatchHandler := deps.budgetWatch
	officerRefresher := deps.officerRefresh
	deliveryRelationshipHandler := deps.deliveryRelationship
	budgetHandler := deps.budget
	budgetTransparencyHandler := deps.budgetTransparency
	departmentBudgetHandler := deps.departmentBudget
	policyNoteHandler := deps.policyNote
	announcementCandidateHandler := deps.annDraft
	cmHandler := deps.cm
	participationHandler := deps.participation
	deptHandler := deps.dept
	insightsHandler := deps.insights
	publicDashboardHandler := deps.publicDashboard
	socialHandler := deps.social
	deviceHandler := deps.device
	appConfigHandler := deps.appConfig
	productFeedbackHandler := deps.feedback
	openDataHandler := deps.openData
	auditHandler := deps.audit
	auditStore := deps.auditStore
	dataRightsHandler := deps.dataRights
	moderationHandler := deps.moderation
	metricsRegistry := deps.metrics
	schemeHandler := deps.scheme
	heritageHandler := deps.heritage
	wardHandler := deps.wards
	damHandler := deps.dams
	areaHandler := deps.areas

	authLimiter := ratelimit.New(15, time.Minute)
	issueLimiter := ratelimit.New(20, time.Hour)
	voteLimiter := ratelimit.New(60, time.Minute)
	anonLimiter := ratelimit.New(5, time.Hour)
	visitLimiter := ratelimit.New(60, time.Minute)
	pageLimiter := ratelimit.New(180, time.Minute)
	conditionLimiter := ratelimit.New(60, time.Hour)
	officialReplyLimiter := ratelimit.New(30, time.Minute)
	clientLogLimiter := ratelimit.New(10, time.Minute)
	feedbackLimiter := ratelimit.New(5, time.Hour)
	// X accountability actions (link a post, record a reply, tag edits, handle
	// suggestions, share card) get their own budget so they never eat the
	// issue-creation quota.
	socialLimiter := ratelimit.New(120, time.Hour)
	// "Check now" reads several government sites, so it is kept to a few an hour.
	budgetWatchLimiter := ratelimit.New(6, time.Hour)
	// Generous per-IP ceiling on the public read surface — not meant to throttle
	// normal browsing/polling, only to blunt scraping/DoS-shaped hammering of the
	// unauthenticated GET endpoints (issues, map data, home feed, etc). A single
	// page load fans out to several of these (feed + map points + stats), and map
	// panning refires them, so keep the ceiling well above real interactive use.
	publicReadLimiter := ratelimit.New(300, time.Minute)
	// Live official contacts proxy upstream government sites on a cache miss;
	// a tighter per-IP ceiling keeps a scraper from turning us into one.
	liveContactsLimiter := ratelimit.New(60, time.Minute)
	followLimiter := ratelimit.New(60, time.Hour)
	// Starting a petition: the check is run while writing, publishing is rare.
	petitionCheckLimiter := ratelimit.New(60, time.Hour)
	petitionCreateLimiter := ratelimit.New(5, time.Hour)
	// Signing has its own per-IP budget, apart from issue votes. The per-account
	// signing quotas are counted in the signing transaction (store); a
	// withdrawal has its own budget, per account and per IP, so a signing limit
	// can never trap someone's support on a petition. Appended last so earlier
	// limiters keep their ids in the shared Postgres store.
	petitionSignLimiter := ratelimit.New(60, time.Minute)
	petitionWithdrawLimiter := ratelimit.New(120, time.Minute)
	petitionWithdrawAccountLimiter := ratelimit.New(max(cfg.Petition.WithdrawPerMinute, 1), time.Minute)
	withdrawPerAccount := func(next http.Handler) http.Handler { return next }
	if cfg.Petition.WithdrawPerMinute > 0 {
		withdrawPerAccount = petitionWithdrawAccountLimiter.MiddlewareBy(accountKey)
	}

	// Audit middleware for privileged groups (records mutations by admins /
	// officials / representatives). The HMAC key for the IP hash is the JWT secret.
	auditMW := handler.AuditMutations(auditStore, cfg.JWTSecret)

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(visitorAddress)
	r.Use(middleware.Recoverer)
	r.Use(requestLogger(logger))
	// Operational metrics: record every request under its matched route pattern.
	r.Use(metricsRegistry.Middleware)
	r.Use(secureHeaders(cfg))
	r.Use(limitRequestBody)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   cfg.CORSOrigins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		ExposedHeaders:   []string{"Link", "X-Next-Cursor", "X-Has-More"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		httputil.WriteJSON(w, http.StatusOK, map[string]any{"ok": true})
	})

	// Prometheus metrics for operational/SLO monitoring (request rate, errors,
	// latency). Scraped internally; nginx does not expose it publicly.
	r.Get("/metrics", metricsRegistry.Handler)

	// Crawlable index of public issues + reference pages (nginx proxies it).
	r.Get("/sitemap.xml", deps.sitemap.Serve)
	r.Get("/sitemap-{section}.xml", deps.sitemap.ServeSection)
	// Short share link with an Open Graph card for X/WhatsApp unfurls (nginx proxies /i/).
	r.Get("/i/{id}", deps.social.ShareLink)
	// Per-URL <head> fragment (title, description, canonical, hreflang, OG) that
	// nginx SSI-includes into the client-render app shell. Internal to nginx.
	r.Get("/seo/head", deps.seoHead.Serve)
	// The petition pages' body text, SSI-included into <app-root>. Internal too.
	r.Get("/seo/body", deps.seoHead.ServeBody)
	// Removed police offices: 301 to the page that covers them, else an empty
	// 404 (nginx then serves the app). Internal to nginx, like /seo/head.
	r.Get("/police/offices/{id}", deps.police.PoliceOfficeMoved)
	// HEAD too (link checkers, some crawlers): chi would answer 405, which nginx passes on.
	r.Head("/police/offices/{id}", deps.police.PoliceOfficeMoved)
	// The same for a station whose second entry was merged.
	r.Get("/police/stations/{id}", deps.police.PoliceStationMoved)
	r.Head("/police/stations/{id}", deps.police.PoliceStationMoved)
	// Removed hospitals (the Google Maps rows retired 2026-11-25): 301 to the
	// official record or the district list, else an empty 404. Internal to nginx.
	r.Get("/hospitals/{id}", deps.hospital.HospitalMoved)
	r.Head("/hospitals/{id}", deps.hospital.HospitalMoved)

	r.Get("/readyz", func(w http.ResponseWriter, r *http.Request) {
		c, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := pool.Ping(c); err != nil {
			httputil.WriteJSON(w, http.StatusServiceUnavailable, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		httputil.WriteJSON(w, http.StatusOK, map[string]any{"ok": true})
	})

	r.Route("/api/v1", func(r chi.Router) {
		// Compress JSON/HTML/etc. API responses at scale (Phase 2a). middleware.Compress
		// only compresses its allow-listed content types (application/json, text/html,
		// ...) — text/event-stream is not on that list, so the budget SSE stream
		// (GET /api/v1/budget/stream) is left uncompressed/unbuffered as required.
		r.Use(middleware.Compress(5))

		r.Get("/ping", func(w http.ResponseWriter, _ *http.Request) {
			httputil.WriteJSON(w, http.StatusOK, map[string]any{"message": "pong"})
		})

		// Remote config + forced-upgrade gate — every client hits this on launch
		// (before auth) to learn the minimum-supported version and feature flags.
		r.Get("/app-config", appConfigHandler.Get)

		// Open data: public CSV / GeoJSON exports of the (already-public) civic
		// dataset, backing the /open-data transparency page.
		r.Get("/open-data/issues.csv", openDataHandler.IssuesCSV)
		r.Get("/open-data/issues.geojson", openDataHandler.IssuesGeoJSON)
		r.Get("/open-data/summary.csv", openDataHandler.SummaryCSV)
		r.Get("/open-data/budget.json", openDataHandler.BudgetJSON)
		r.Get("/open-data/budget.csv", openDataHandler.BudgetCSV)
		r.Get("/open-data/announcements.csv", openDataHandler.AnnouncementsCSV)
		r.Get("/open-data/works.geojson", openDataHandler.WorksGeoJSON)

		r.Route("/auth", func(r chi.Router) {
			r.With(authLimiter.Middleware).Post("/register", authHandler.Register)
			r.With(authLimiter.Middleware).Post("/login", authHandler.Login)
			r.With(authLimiter.Middleware).Post("/google", authHandler.GoogleSignIn)
			r.With(authLimiter.Middleware).Post("/apple", authHandler.AppleSignIn)
			r.With(authLimiter.Middleware).Post("/refresh", authHandler.Refresh)

			r.Group(func(r chi.Router) {
				r.Use(auth.Authenticate(tokens))
				r.Get("/me", authHandler.Me)
				r.Post("/logout", authHandler.Logout)
			})
		})

		r.Group(func(r chi.Router) {
			r.Use(auth.Authenticate(tokens))
			r.Use(auth.RequireRoles("admin"))
			r.Use(auditMW)
			// Government X directory (agencies) + elected/executive office handles.
			r.Get("/admin/social/directory", socialHandler.Directory)
			// Commitment evidence review queue (documents the daily watcher matched to a pledge).
			r.Get("/admin/commitment-candidates", commitmentWatchHandler.Candidates)
			r.Post("/admin/commitment-candidates/{id}/approve", commitmentWatchHandler.Approve)
			r.Post("/admin/commitment-candidates/{id}/reject", commitmentWatchHandler.Reject)
			r.Post("/admin/commitment-watch/run", commitmentWatchHandler.RunNow)
			// Next year's budget documents found by the watcher; check now.
			r.Get("/admin/budget-rollover", budgetWatchHandler.Status)
			r.With(budgetWatchLimiter.Middleware).Post("/admin/budget-rollover/run", budgetWatchHandler.RunNow)
			// Policy Note tables: check against the PDF page, approve or reject.
			r.Get("/admin/policy-note-tables", policyNoteHandler.Tables)
			r.Post("/admin/policy-note-tables/{id}/approve", policyNoteHandler.Approve)
			r.Post("/admin/policy-note-tables/{id}/reject", policyNoteHandler.Reject)
			// Budget announcements drafted from the speech: check, approve or reject.
			r.Get("/admin/budget-announcement-candidates", announcementCandidateHandler.Candidates)
			r.Post("/admin/budget-announcement-candidates/{id}/approve", announcementCandidateHandler.Approve)
			r.Post("/admin/budget-announcement-candidates/{id}/reject", announcementCandidateHandler.Reject)
			// Weekly officer refresh: runs, what changed, run now, mark reviewed.
			r.Get("/admin/officer-updates", officerRefresher.Updates)
			r.Post("/admin/officer-updates/run", officerRefresher.RunNow)
			r.Post("/admin/officer-updates/{id}/reviewed", officerRefresher.MarkReviewed)
			r.Post("/admin/social/directory", socialHandler.SaveAgency)
			r.Get("/admin/social/directory/{id}/history", socialHandler.AgencyHistory)
			r.Get("/admin/social/officials", socialHandler.OfficialHandles)
			r.Post("/admin/social/officials", socialHandler.SaveOfficialHandle)
			r.Get("/admin/social/feedback", socialHandler.Feedback)
			r.Post("/admin/social/feedback/review", socialHandler.ReviewFeedback)
			// Admin-access audit log (review privileged actions).
			r.Get("/admin/audit-log", auditHandler.List)
			r.Get("/admin/visits", visitHandler.Weeks)
			r.Get("/admin/page-views", visitHandler.Pages)
			r.Get("/admin/area-follows", areaHandler.Counts)
			r.Get("/users", usersHandler.List)
			// Admin provisioning: create a user with a generated temp password,
			// rename one, or reset a password (each temp password returned once).
			r.Post("/admin/users", usersHandler.AdminCreate)
			r.Patch("/users/{id}", usersHandler.AdminUpdate)
			r.Post("/users/{id}/reset-password", usersHandler.ResetPassword)
			r.Post("/users/{id}/admin-role", usersHandler.GrantAdmin)
			r.Delete("/users/{id}/admin-role", usersHandler.RevokeAdmin)
			// Generic role assignment — allowlisted roles only (e.g. crime_insights).
			r.Post("/users/{id}/roles/{role}", usersHandler.GrantRole)
			r.Delete("/users/{id}/roles/{role}", usersHandler.RevokeRole)
			r.Delete("/users/{id}", usersHandler.Delete)
			// Issue moderation — admins can permanently remove any issue.
			r.Delete("/issues/{id}", issueHandler.Delete)
			// NammaTN's own voice on an issue: hide + lock from public view, and
			// reply as the site (not as the government).
			r.Put("/admin/issues/{id}/visibility", issueHandler.AdminSetVisibility)
			r.Post("/admin/issues/{id}/platform-reply", issueHandler.PlatformReply)
			// Corrections by the daily review: category, place, department, duplicates
			// and reports that say too little. Never the reporter's own words.
			r.Patch("/admin/issues/{id}", issueHandler.AdminCorrect)
			r.Put("/admin/issues/{id}/duplicate", issueHandler.AdminSetDuplicate)
			r.Put("/admin/issues/{id}/needs-details", issueHandler.AdminSetNeedsDetails)
			r.Put("/admin/issues/{id}/photo-hidden", issueHandler.AdminSetPhotoHidden)
			// Job notices: what each says about its posts, by the daily reading.
			r.Get("/admin/jobs/to-read", deps.jobs.AdminToRead)
			r.Put("/admin/jobs/{id}/reading", deps.jobs.AdminSaveReading)

			// UGC moderation queue: list content with open flags, and hide / remove /
			// dismiss a flagged item (App Store Guideline 1.2 takedown workflow).
			r.Get("/admin/flags", moderationHandler.AdminListFlags)
			r.Post("/admin/flags/action", moderationHandler.AdminActOnFlag)
			// Makkal Arangam moderation: every petition, hide/publish, merge, place.
			r.Get("/admin/petitions", participationHandler.AdminListPetitions)
			r.Put("/admin/petitions/{id}/visibility", participationHandler.AdminSetPetitionVisibility)
			r.Post("/admin/petitions/{id}/merge", participationHandler.AdminMergePetition)
			r.Patch("/admin/petitions/{id}", participationHandler.AdminUpdatePetition)
			r.Post("/admin/petitions/{id}/move-to-report", participationHandler.AdminMovePetitionToReport)
			// Official links under a petition: list, add (admin: approved; review: proposed), approve or reject.
			r.Get("/admin/petitions/{id}/links", participationHandler.AdminPetitionLinks)
			r.Post("/admin/petitions/{id}/links", participationHandler.AdminAddPetitionLink)
			r.Put("/admin/petition-links/{id}", participationHandler.AdminReviewPetitionLink)
			r.Get("/admin/feedback", productFeedbackHandler.AdminList)
			r.Get("/admin/feedback/summary", productFeedbackHandler.AdminSummary)
			r.Patch("/admin/feedback/{id}", productFeedbackHandler.AdminUpdate)

			// Government-official assignment management: promote a citizen to an
			// official scoped to a department/office, list the roster, and revoke.
			r.Post("/admin/officials", officialHandler.Promote)
			r.Get("/admin/officials", officialHandler.ListAll)
			r.Get("/admin/officials/{userId}", officialHandler.ListForUser)
			r.Delete("/admin/officials/{assignmentId}", officialHandler.Revoke)

			// Elected-representative (MLA/MP) assignment management.
			r.Post("/admin/representatives", representativeHandler.Assign)
			r.Get("/admin/representatives", representativeHandler.ListAll)
			r.Delete("/admin/representatives/{assignmentId}", representativeHandler.Revoke)

			// Issue category management — create, update, list all (including inactive).
			r.Get("/admin/categories", issueHandler.AdminListCategories)
			r.Post("/admin/categories", issueHandler.AdminCreateCategory)
			r.Put("/admin/categories/{id}", issueHandler.AdminUpdateCategory)

			// Per-constituency portal enable/disable (staged MLA rollout).
			r.Get("/admin/constituency-portals", constituencyPortalHandler.AdminList)
			r.Put("/admin/constituency-portals/{acNumber}", constituencyPortalHandler.AdminSetEnabled)

			// Compact confidential summary for the home dashboard (total / confidential / by-category).
			r.Get("/admin/insights/confidential-summary", insightsHandler.ConfidentialSummary)

			// Industries Data Desk: ingestion candidates are always reviewed before
			// publication. Accepted MoUs can then receive source-backed milestones
			// and district/project constraints as implementation evidence arrives.
			r.Get("/admin/industries/candidates", industryHandler.AdminCandidates)
			r.Post("/admin/industries/candidates", industryHandler.AdminCreateCandidates)
			r.Post("/admin/industries/candidates/{id}/review", industryHandler.AdminReviewCandidate)
			r.Put("/admin/industries/events", industryHandler.AdminUpsertEvent)
			r.Put("/admin/industries/sources", industryHandler.AdminUpsertSource)
			r.Post("/admin/industries/mous/{id}/milestones", industryHandler.AdminAddMilestone)
			r.Post("/admin/industries/constraints", industryHandler.AdminAddConstraint)
		})

		// Police officer assignment management: promote a citizen to a police officer
		// scoped to a station/unit/wing/state, list the roster, and revoke.
		// Admin-provisioned only (state admins enrol by email from the People tab).
		r.Group(func(r chi.Router) {
			r.Use(auth.Authenticate(tokens))
			r.Use(auth.RequireRoles("admin"))
			r.Use(auditMW)
			r.Post("/admin/police-officers", policeAssignmentHandler.AssignOfficer)
			r.Get("/admin/police-officers", policeAssignmentHandler.ListOfficers)
			r.Delete("/admin/police-officers/{id}", policeAssignmentHandler.RevokeOfficer)
		})

		// Hospital manager enrolment — delegated down the health hierarchy: admin &
		// ministry (health_dept) for any hospital, a district officer (health_district)
		// for hospitals in their district (enforced per-request in the handler).
		r.Group(func(r chi.Router) {
			r.Use(auth.Authenticate(tokens))
			r.Use(auth.RequireRoles("health_dept", "health_district", "admin"))
			r.Use(auditMW)
			r.Post("/admin/hospitals/{id}/managers", hospitalHandler.AssignManager)
			r.Get("/admin/hospitals/{id}/managers", hospitalHandler.ListManagers)
			r.Delete("/admin/hospital-managers/{assignmentId}", hospitalHandler.RevokeManager)

			// Budget department allocation is now in the finance+admin group below
			// (finance staff can also set allocations, not just admins).

			// Right-to-Service: flag overdue grievances and escalate to dept leads.
			r.Post("/admin/service/sweep-breaches", serviceHandler.SweepBreaches)
		})

		// Makkal Arangam — only an admin publishes a consultation (it once sat
		// in the health group above, which let health staff create them).
		r.Group(func(r chi.Router) {
			r.Use(auth.Authenticate(tokens))
			r.Use(auth.RequireRoles("admin"))
			r.Use(auditMW)
			r.Post("/admin/consultations", participationHandler.CreateConsultation)
		})

		// State budget — consolidated fiscal position + department allocations/actuals
		// are editable by Finance staff as well as admins.
		r.Group(func(r chi.Router) {
			r.Use(auth.Authenticate(tokens))
			r.Use(auth.RequireRoles("finance", "admin"))
			r.Use(auditMW)
			r.Put("/admin/budget/state", budgetHandler.UpsertState)
			// Finance-authorized department writes (any department, no dept-scope check).
			r.Put("/admin/budget/departments/{slug}/allocation", budgetHandler.UpsertAllocation)
			r.Put("/admin/budget/departments/{slug}/actuals", budgetHandler.AdminUpdateActuals)
			r.Put("/admin/budget/departments/{slug}/opening-debt", budgetHandler.AdminSetOpeningDebt)
			// One Finance Portal row save (allocation + actuals + opening debt) in one transaction.
			r.Patch("/admin/budget/departments/{slug}", budgetHandler.AdminSaveDepartmentRow)
			// Finance-authorized quarter upsert (any department, no dept-scope check).
			r.Put("/admin/budget/departments/{slug}/quarters/{quarter}", budgetHandler.AdminUpsertQuarter)
			// Government schemes — finance staff can create, update and delete schemes.
			r.Post("/admin/schemes", schemeHandler.Create)
			r.Put("/admin/schemes/{slug}", schemeHandler.Update)
			r.Delete("/admin/schemes/{slug}", schemeHandler.Delete)
			r.Post("/admin/delivery-relationships", deliveryRelationshipHandler.Create)
			r.Put("/admin/delivery-relationships/{id}", deliveryRelationshipHandler.Update)
			r.Delete("/admin/delivery-relationships/{id}", deliveryRelationshipHandler.Delete)
			// P5: Fiscal-trend CRUD.
			r.Put("/admin/budget/trend/{year}", budgetHandler.UpsertTrend)
			r.Delete("/admin/budget/trend/{year}", budgetHandler.DeleteTrend)
			// P5: Clone-forward a financial year (explicit admin action).
			r.Post("/admin/budget/fiscal-years", budgetHandler.CloneFiscalYear)
			r.Get("/admin/budget/fiscal-years", budgetHandler.AdminYears)
			r.Post("/admin/budget/fiscal-years/{year}/publish", budgetHandler.PublishFiscalYear)
			// P5: Recent-changes activity feed (read-only, but finance/admin scoped).
			r.Get("/admin/budget/activity", budgetHandler.ActivityFeed)
		})

		// District health officer enrolment — admin & ministry only (a district
		// officer cannot create other district officers).
		r.Group(func(r chi.Router) {
			r.Use(auth.Authenticate(tokens))
			r.Use(auth.RequireRoles("health_dept", "admin"))
			r.Use(auditMW)
			r.Post("/admin/health-districts/{districtId}/officers", hospitalHandler.AssignDistrictOfficer)
			r.Get("/admin/health-districts/{districtId}/officers", hospitalHandler.ListDistrictOfficers)
			r.Delete("/admin/health-district-officers/{assignmentId}", hospitalHandler.RevokeDistrictOfficer)
		})

		// Crime & safety insights — aggregate-only analytics over the confidential
		// issue categories (corruption, crime, women-safety, public-safety).
		// Restricted to users granted the 'crime_insights' role (admins included);
		// police officers can also view these aggregates via the police portal.
		r.Group(func(r chi.Router) {
			r.Use(auth.Authenticate(tokens))
			r.Use(auth.RequireRoles("crime_insights", "admin", "police"))
			r.Use(auditMW)
			r.Get("/admin/insights/crime", insightsHandler.Crime)
			// Phase 4: Public police-responsiveness scorecard (gated by same role):
			// state-wide + per-district totals/resolved/rate/avg-response-time for
			// issues routed to a police station. Aggregate only — no individual report.
			r.Get("/insights/police-responsiveness", insightsHandler.PoliceResponsiveness)
		})

		// Chief-Minister / ministers governance dashboard — restricted to the
		// 'cm_dashboard' role (admins included); deeper insights kept off the public view.
		r.Group(func(r chi.Router) {
			r.Use(auth.Authenticate(tokens))
			r.Use(auth.RequireRoles("cm_dashboard", "admin"))
			r.Use(auditMW)
			r.Get("/admin/cm/overview", cmHandler.Overview)
		})

		// Elected-representative workspace — requires the 'representative' role; the
		// reply endpoint additionally checks the issue is in their constituency.
		r.Group(func(r chi.Router) {
			r.Use(middleware.Timeout(30 * time.Second))
			r.Use(auth.Authenticate(tokens))
			r.Use(auth.RequireRoles("representative"))
			r.Use(auditMW)
			r.Get("/rep/me", representativeHandler.Me)
			r.Get("/rep/queue", representativeHandler.Queue)
			r.Get("/rep/summary", representativeHandler.Summary)
			// MLA Command Centre — seat-scoped analytics (scope from the active
			// MLA assignment, fail-closed; aggregate-only).
			r.Get("/rep/insights", representativeHandler.Insights)
			r.Get("/rep/insights/hotspots", representativeHandler.InsightsHotspots)
			r.Get("/rep/insights/wards", representativeHandler.InsightsWards)
			r.Get("/rep/insights/wards/geo", representativeHandler.InsightsWardsGeo)
			r.Get("/rep/engagement/summary", representativeHandler.EngagementSummary)
			r.With(officialReplyLimiter.Middleware).Post("/issues/{id}/representative-reply", representativeHandler.Reply)
		})

		// Government-official workspace — requires the 'official' role, or 'admin'
		// acting as a department via ?department=<slug> (see
		// OfficialHandler.actingScope; fail-closed without a valid slug — an admin
		// never gets every department's issues through this surface). The reply
		// endpoint additionally checks the official's department/jurisdiction scope.
		r.Group(func(r chi.Router) {
			r.Use(middleware.Timeout(30 * time.Second))
			r.Use(auth.Authenticate(tokens))
			r.Use(auth.RequireRoles("official", "admin"))
			r.Use(auditMW)
			r.Get("/official/me", officialHandler.Me)
			r.Get("/official/queue", officialHandler.Queue)
			r.Get("/official/summary", officialHandler.Summary)
			r.Get("/official/insights", officialHandler.Insights)
			// Phase 2: GIS — scoped map markers, grid density hotspots, and
			// per-district rollups for the department portal's map view.
			r.Get("/official/points", officialHandler.Points)
			r.Get("/official/insights/hotspots", officialHandler.Hotspots)
			r.Get("/official/insights/geo", officialHandler.Geo)
			r.With(officialReplyLimiter.Middleware).Post("/issues/{id}/official-reply", officialHandler.Reply)
			// Phase 3: bulk triage — move up to 50 in-scope issues to the same
			// service status in one call; duplicate-suggestion lookup for an issue
			// in scope (see IssueStore.OfficialNearbyIssues).
			r.With(officialReplyLimiter.Middleware).Post("/official/issues/bulk-status", officialHandler.BulkStatus)
			r.Get("/official/issues/{id}/nearby", officialHandler.Nearby)
			// Delegated district-staff provisioning — a state-level department lead
			// manages district-scoped staff for their OWN department. The 'official'
			// role gate is coarse; the fine (state-lead-of-this-department) check is
			// enforced inside the handler.
			r.Post("/department/officers", departmentPortalHandler.ProvisionDistrictOfficer)
			r.Get("/department/officers", departmentPortalHandler.ListDepartmentOfficers)
			r.Delete("/department/officers/{id}", departmentPortalHandler.RevokeDistrictOfficer)
		})

		// Phase 4: generic cross-portal analytics — the same rich Insights/Points/
		// Hotspots/Geo payload /official/* has always served an official, now
		// available to every portal role (official, police, health tiers) through
		// one shared, portalscope-gated surface (see internal/portalscope). Read-only
		// (GET-only), so this widens WHO can read scoped analytics, not what any
		// existing role can already see: an official's own scope here is byte-
		// identical to /official/insights (see portalscope's equivalence test).
		r.Group(func(r chi.Router) {
			r.Use(middleware.Timeout(30 * time.Second))
			r.Use(auth.Authenticate(tokens))
			r.Use(auth.RequireRoles("official", "police", "health_dept", "health_district", "hospital_manager", "admin"))
			r.Use(auditMW)
			r.Get("/portal/insights", portalHandler.Insights)
			// PWD/WRD asset management: add/correct assets, log storage levels.
			// Guarded in-handler on a public-works assignment (or admin).
			r.Post("/portal/water-assets", waterAssetHandler.Create)
			r.Put("/portal/water-assets/{id}", waterAssetHandler.Update)
			r.Put("/portal/water-assets/{id}/storage", waterAssetHandler.UpdateStorage)
			// Natural Resources mineral-asset registry: add/correct assets, set
			// lifecycle status. Guarded in-handler on a natural-resources
			// assignment (or admin).
			r.Post("/portal/mineral-assets", mineralAssetHandler.Create)
			r.Put("/portal/mineral-assets/{id}", mineralAssetHandler.Update)
			r.Put("/portal/mineral-assets/{id}/status", mineralAssetHandler.SetStatus)
			// Energy Department portal: the tier context for the shell, grid-KPI
			// maintenance (ministry tier), and manual substation entry/correction.
			// Guarded in-handler on an energy assignment (or admin) — no new JWT
			// role; Issues/Insights/Map reuse the generic /portal/* + /issues feeds.
			r.Get("/energy-portal/me", energyHandler.PortalContext)
			r.Put("/energy-portal/kpis", energyHandler.UpsertKPIs)
			r.Post("/energy-portal/substations", energyHandler.CreateSubstation)
			r.Put("/energy-portal/substations/{id}", energyHandler.UpdateSubstation)
			// Generation stations — statewide power-source registry, ministry-gated
			// in-handler (like grid KPIs).
			r.Post("/energy-portal/generation", energyHandler.CreateGeneration)
			r.Put("/energy-portal/generation/{id}", energyHandler.UpdateGeneration)
			r.Delete("/energy-portal/generation/{id}", energyHandler.DeleteGeneration)
			// Data sources: freshness of every official feed behind /energy (any
			// energy official); "Refresh now" for the automatic feeds (ministry tier).
			r.Get("/energy-portal/sources", energyHandler.Sources)
			r.Post("/energy-portal/sources/{key}/refresh", energyHandler.RefreshSource)
			r.Get("/portal/points", portalHandler.Points)
			r.Get("/portal/insights/hotspots", portalHandler.Hotspots)
			r.Get("/portal/insights/geo", portalHandler.Geo)
			// H1 HRM cross-department consolidation: the cadre-strength matrix
			// across every department. RequireRoles above only admits 'official'
			// (+ admin etc.) coarsely; the handler itself gates on a live
			// hr-management assignment (docs/nrd-hrm-departmental-portals.md
			// §6.2 — no new JWT role).
			r.Get("/portal/hrm/cadre-strength", hrmHandler.CadreStrength)
			// H2 (docs/nrd-hrm-departmental-portals.md §6.2, G10): AIS roster +
			// officer↔post mapping maintenance moves out of the admin-only group
			// into this shared /portal group so HR Management officials can
			// maintain the cadre. RequireRoles above only admits 'official' (+
			// admin etc.) coarsely; AISOfficerHandler.canManage gates the actual
			// write on a live hr-management assignment (or admin) — no new JWT
			// role. Reads (List/Get/ListAssignments) stay public below.
			r.Post("/ais-officers", aisOfficerHandler.Create)
			r.Put("/ais-officers/{id}", aisOfficerHandler.Update)
			r.Delete("/ais-officers/{id}", aisOfficerHandler.Delete)
			r.Put("/officer-assignments", aisOfficerHandler.SetAssignment)
			r.Delete("/officer-assignments", aisOfficerHandler.ClearAssignment)
			// Full org-structure editing on the department page
			// (docs/nrd-hrm-departmental-portals.md §6.2): add / edit / delete /
			// reparent a post. RequireRoles above only admits 'official' (+
			// admin etc.) coarsely; DepartmentOrgHandler.authorizeStructure
			// gates the actual write per-post — admin, a department LEAD of
			// that specific department, or an hr-management assignment — no
			// new JWT role.
			r.Post("/departments/{slug}/org-members", departmentOrgHandler.Add)
			r.Put("/org-members/{id}", departmentOrgHandler.Update)
			r.Delete("/org-members/{id}", departmentOrgHandler.Delete)
			r.Put("/org-members/{id}/parent", departmentOrgHandler.Reparent)

			// Per-department workforce (cadre-strength) writes — a whole-service
			// line or a posting within a service, sanctioned/in-position (vacant
			// is derived). Same coarse gate as above; HRMHandler.authorizeDept
			// gates per-department: admin, a LEAD of that department, or an
			// hr-management assignment. Figures roll up into the HRM consolidated
			// matrix (GET /portal/hrm/cadre-strength).
			r.Put("/departments/{slug}/cadre-strength", hrmHandler.UpsertCadreStrength)
			r.Delete("/departments/{slug}/cadre-strength", hrmHandler.DeleteCadreStrength)
		})

		// Police officer workspace — requires the 'police' role (admins included);
		// returns the officer's own scoped assignments so the client can render
		// their jurisdiction, plus the assignment-scoped issue queue and summary.
		// An admin with no police_assignments row sees empty/zeroed data on the
		// GET routes and still can't act-on-issue or provision officers, since
		// those checks require a real assignment underneath this role gate.
		r.Group(func(r chi.Router) {
			r.Use(middleware.Timeout(30 * time.Second))
			r.Use(auth.Authenticate(tokens))
			r.Use(auth.RequireRoles("police", "admin"))
			r.Use(auditMW)
			r.Get("/police/me", policeAssignmentHandler.MyAssignments)
			r.Get("/police/queue", policeDeskHandler.Queue)
			r.Get("/police/summary", policeDeskHandler.Summary)
			// Phase 4: Operational metrics — response/resolution times, status and
			// category/severity/wing/district breakdowns, scoped to the officer's assignments.
			r.Get("/police/insights", policeDeskHandler.Insights)
			// Phase 3: Police authority-to-act — change the police_status track,
			// attach a FIR/CSR reference, and post a citizen-visible update.
			r.With(officialReplyLimiter.Middleware).Post("/issues/{id}/police-action", policeActionHandler.Act)
			// Delegated provisioning: state-scope officers can create/list/revoke
			// station/unit/wing assignments without platform-admin rights.
			r.Post("/police/officers", policePortalHandler.ProvisionOfficer)
			r.Get("/police/officers", policePortalHandler.ListPortalOfficers)
			r.Delete("/police/officers/{id}", policePortalHandler.RevokePortalOfficer)
		})

		// Hospital stewardship workspace — a hospital manager (or an admin) maintains
		// the hospitals they are assigned to. PUT additionally checks per-hospital scope.
		r.Group(func(r chi.Router) {
			r.Use(middleware.Timeout(30 * time.Second))
			r.Use(auth.Authenticate(tokens))
			r.Use(auth.RequireRoles("hospital_manager", "health_district", "health_dept", "admin"))
			r.Use(auditMW)
			r.Get("/hospital-admin/me", hospitalHandler.MyHospitals)
			r.Put("/hospitals/{id}", hospitalHandler.Update)
		})

		// Health portal context — returns the signed-in user's portal tier (ministry /
		// district / hospital) and scope summary. Used by the standalone portal shell.
		r.Group(func(r chi.Router) {
			r.Use(middleware.Timeout(30 * time.Second))
			r.Use(auth.Authenticate(tokens))
			r.Use(auth.RequireRoles("health_dept", "health_district", "hospital_manager", "admin"))
			r.Use(auditMW)
			r.Get("/health-portal/me", hospitalHandler.PortalContextHandler)
			r.Get("/health-portal/insights", hospitalHandler.PortalInsights)
			r.Get("/health-portal/issues", hospitalHandler.PortalIssues)
			r.Post("/health-portal/issues/{id}/reply", hospitalHandler.PortalIssueReply)
			// Lightweight operational check-in: report currently-available beds.
			r.Post("/health-portal/hospitals/{id}/bed-status", hospitalHandler.ReportBedStatus)
		})

		// Health-department master-list curation — a statewide health_dept user (or
		// admin) creates / fully-edits / deletes hospital records to clean up the
		// imported directory (fix types, merge duplicates, add beds).
		r.Group(func(r chi.Router) {
			r.Use(middleware.Timeout(30 * time.Second))
			r.Use(auth.Authenticate(tokens))
			r.Use(auth.RequireRoles("health_dept", "admin"))
			r.Use(auditMW)
			r.Post("/health/hospitals", hospitalHandler.CreateHospital)
			r.Put("/health/hospitals/{id}", hospitalHandler.UpdateHospitalFull)
			r.Delete("/health/hospitals/{id}", hospitalHandler.DeleteHospital)
		})

		// State-budget actuals — a department official (or admin) maintains their
		// department's live expenditure. UpdateActuals checks per-department scope.
		r.Group(func(r chi.Router) {
			r.Use(middleware.Timeout(30 * time.Second))
			r.Use(auth.Authenticate(tokens))
			r.Use(auth.RequireRoles("official", "admin"))
			r.Use(auditMW)
			r.Put("/budget/departments/{slug}/actuals", budgetHandler.UpdateActuals)
			// Per-quarter income/expenditure/debt for the financial year.
			r.Put("/budget/departments/{slug}/quarters/{quarter}", budgetHandler.UpdateQuarter)
			// Opening debt carried into the year (the pre-existing balance).
			r.Put("/budget/departments/{slug}/opening-debt", budgetHandler.SetOpeningDebt)
			// Makkal Arangam — an official/admin responds to a citizen idea.
			r.Post("/proposals/{id}/respond", participationHandler.RespondProposal)
			r.With(officialReplyLimiter.Middleware).Post("/petitions/{id}/reply", participationHandler.ReplyPetition)
			// Department announcements — a department user publishes commitments/achievements.
			r.Post("/dept/{slug}/commitments", deptHandler.CreateCommitment)
			r.Post("/dept/{slug}/achievements", deptHandler.CreateAchievement)
			// Tie an announcement item to the department's budget, per financial year.
			r.Put("/dept/{slug}/commitments/{id}/budget", deptHandler.SetCommitmentBudget)
		})

		// Right-to-Service — an official, admin, or in-scope health-tier actor
		// moves a grievance through its service lifecycle. Kept in its own group
		// (wider than the budget/proposals group above) since health-tier actors
		// don't hold the 'official' role but must still be able to act here.
		r.Group(func(r chi.Router) {
			r.Use(middleware.Timeout(30 * time.Second))
			r.Use(auth.Authenticate(tokens))
			r.Use(auth.RequireRoles("official", "admin", "health_dept", "health_district", "hospital_manager", "police"))
			r.Use(auditMW)
			r.Post("/issues/{id}/service-status", serviceHandler.SetStatus)
		})

		// Authenticated write actions: short timeout. Reads are public (see below) —
		// only mutations require a signed-in user.
		r.Group(func(r chi.Router) {
			r.Use(middleware.Timeout(30 * time.Second))
			r.Use(auth.Authenticate(tokens))

			// Media upload: presign a PUT URL so the browser uploads directly to
			// MinIO (local dev and production).
			r.With(issueLimiter.Middleware).Post("/uploads/presign", uploadHandler.Presign)

			// Citizen issue reporting — authenticated citizens only.
			r.With(issueLimiter.Middleware).Post("/issues", issueHandler.Create)

			// Community verification: confirm/dispute the report or the fix, and the
			// reporter marking their own issue fixed.
			r.With(voteLimiter.Middleware).Post("/issues/{id}/vote", issueHandler.Vote)
			r.With(voteLimiter.Middleware).Delete("/issues/{id}/vote", issueHandler.RetractVote)

			// User profile — read/update personal details (auth required).
			r.Get("/profile", profileHandler.Get)
			r.Put("/profile", profileHandler.Update)

			// DPDP data-principal rights: export everything we hold about you, and
			// self-service account erasure (authored public reports are anonymized).
			r.Get("/me/data-export", dataRightsHandler.Export)
			r.Delete("/me", dataRightsHandler.DeleteMe)
			r.With(issueLimiter.Middleware).Post("/issues/{id}/mark-fixed", issueHandler.MarkFixed)
			// Reporter toggles their issue's public visibility.
			r.Post("/issues/{id}/visibility", issueHandler.SetVisibility)
			// Reporter or admin re-routes an issue to a different department.
			r.Post("/issues/{id}/reassign", issueHandler.Reassign)
			// Reporter rates the service after the department resolves it.
			r.Post("/issues/{id}/service-feedback", serviceHandler.Feedback)
			// Makkal Arangam — citizens submit ideas, upvote, and respond to consultations.
			// The older create route shares the petition checks and their limit.
			r.With(petitionCreateLimiter.Middleware).Post("/proposals", participationHandler.CreateProposal)
			r.With(petitionSignLimiter.Middleware).Post("/proposals/{id}/upvote", participationHandler.UpvoteProposal)
			r.With(petitionCheckLimiter.Middleware).Post("/petitions/check", participationHandler.CheckPetition)
			r.With(petitionCreateLimiter.Middleware).Post("/petitions", participationHandler.CreatePetition)
			r.With(petitionSignLimiter.Middleware).Post("/petitions/{id}/sign", participationHandler.SignPetition)
			r.With(petitionWithdrawLimiter.Middleware, withdrawPerAccount).Delete("/petitions/{id}/sign", participationHandler.WithdrawSignature)
			r.Post("/consultations/{id}/respond", participationHandler.RespondConsultation)

			// UGC safeguards (Apple Guideline 1.2 / Google UGC policy): report
			// objectionable content, list your blocks, and block / unblock a citizen.
			r.Post("/flags", moderationHandler.FlagContent)
			r.Get("/me/blocks", moderationHandler.MyBlocks)
			r.Post("/users/{id}/block", moderationHandler.BlockUser)
			r.Delete("/users/{id}/block", moderationHandler.UnblockUser)

			// Issue updates (notes and fix evidence) — authenticated citizens only.
			r.With(issueLimiter.Middleware).Post("/issues/{id}/updates", issueHandler.AddUpdate)
			// X accountability: link a citizen's own X post / an official's reply.
			r.With(socialLimiter.Middleware).Post("/issues/{id}/x/posts", socialHandler.RecordPost)
			r.With(socialLimiter.Middleware).Post("/issues/{id}/x/responses", socialHandler.RecordResponse)
			r.With(socialLimiter.Middleware).Post("/issues/{id}/x/card", socialHandler.SetCard)
			r.With(socialLimiter.Middleware).Post("/issues/{id}/x/tag-edits", socialHandler.RecordTagEdit)
			r.With(socialLimiter.Middleware).Post("/issues/{id}/x/handle-suggestions", socialHandler.SuggestHandle)
			r.Delete("/issues/{id}/x/{kind}/{itemId}", socialHandler.Remove)

			// Feed hero "near you" pulse — needs the signed-in user's saved district.
			r.Get("/issues/near-pulse", issueHandler.NearPulse)

			// Engagement: follow/watch an issue.
			r.Post("/issues/{id}/follow", engagementHandler.Follow)
			r.Delete("/issues/{id}/follow", engagementHandler.Unfollow)
			r.Get("/issues/following", engagementHandler.Following)

			// In-app notification center.
			r.Get("/notifications", engagementHandler.ListNotifications)
			r.Get("/notifications/unread-count", engagementHandler.UnreadCount)
			r.Get("/notifications/stream", engagementHandler.NotificationStream)
			r.Post("/notifications/{id}/read", engagementHandler.MarkNotificationRead)
			r.Post("/notifications/read-all", engagementHandler.MarkAllNotificationsRead)
			r.Get("/feedback/mine", productFeedbackHandler.Mine)

			// Push device registry — register the APNs/FCM token after the user
			// grants notification permission, unregister it on logout.
			r.Post("/devices", deviceHandler.Register)
			r.Delete("/devices", deviceHandler.Unregister)
			r.Put("/web-push", deviceHandler.RegisterWeb)

			// Reputation & badges (own).
			r.Get("/users/me/reputation", engagementHandler.MyReputation)
			// Opt in/out of the public Top Contributors leaderboard.
			r.Post("/users/me/leaderboard-opt-in", engagementHandler.SetLeaderboardOptIn)
		})

		// Public, unauthenticated reads — government-reference data is open data
		// (civic transparency): every read renders for everyone. OptionalAuthenticate
		// still captures the user when a token is present (e.g. to reveal edit UI).
		r.Group(func(r chi.Router) {
			r.Use(middleware.Timeout(30 * time.Second))
			r.Use(publicReadLimiter.Middleware)
			r.Use(auth.OptionalAuthenticate(tokens))

			// Consolidated native-app home feed — one round-trip composing near-pulse,
			// recent issues, the viewer's own open reports, leaderboard, top issue
			// types, representatives, and the module registry.
			r.Get("/home", homeHandler.Home)

			// Public accountability projections. These are aggregate-only read models,
			// separate from the authenticated MLA and department workspaces.
			r.Get("/public/assemblies", publicDashboardHandler.ListAssemblies)
			r.Get("/public/assemblies/{slug}", publicDashboardHandler.Assembly)
			r.Get("/public/departments", publicDashboardHandler.ListDepartments)
			r.Get("/public/departments/{slug}", publicDashboardHandler.Department)
			r.Get("/public/ministers", publicDashboardHandler.ListMinisters)
			r.Get("/public/ministers/{slug}", publicDashboardHandler.Minister)

			// Citizen issues.
			r.Get("/issues", issueHandler.List)
			r.Get("/issues/categories", issueHandler.Categories)
			r.Get("/issues/summary", issueHandler.Summary)
			r.Get("/issues/district-counts", issueHandler.DistrictCounts)
			r.Get("/issues/points", issueHandler.Points)
			// Viewport map endpoint: bbox-bounded, server-clustered when dense.
			r.Get("/issues/map-points", issueHandler.MapPoints)
			// Accountability leaderboard — issues ranked per constituency/district.
			r.Get("/issues/leaderboard", issueHandler.Leaderboard)
			r.Get("/issues/scorecard", issueHandler.Scorecard)
			// Duplicate detection at report time (find nearby open issues).
			r.Get("/issues/similar", engagementHandler.Similar)
			r.Get("/issues/{id}", issueHandler.Get)
			r.Get("/issues/{id}/updates", issueHandler.ListUpdates)
			r.Get("/issues/{id}/x", socialHandler.Tracker)
			// Public reputation (points/level/badges only — no PII).
			r.Get("/users/{id}/reputation", engagementHandler.PublicReputation)
			// Public Top Contributors board (opted-in citizens only; display name only).
			r.Get("/users/leaderboard", engagementHandler.ContributorLeaderboard)
			// Anonymous issue reporting — no auth required, rate-limited 5/hour by IP.
			r.With(anonLimiter.Middleware).Post("/issues/anonymous", issueHandler.CreateAnonymous)
			// Private product feedback (anonymous or signed in). This is feedback
			// to NammaTN itself and is never routed to a government office.
			r.With(feedbackLimiter.Middleware).Post("/feedback", productFeedbackHandler.Create)
			// GPS → jurisdiction resolution. Public: the report form uses it before
			// sign-in (and for anonymous reports). Read-only geocode, no PII stored.
			r.Post("/profile/resolve-location", profileHandler.ResolveLocation)

			// Privacy-preserving visitor counter (no PII): record a visit (called
			// once per browser session) and read the public aggregate counts.
			r.With(visitLimiter.Middleware).Post("/stats/visit", visitHandler.Record)
			r.With(pageLimiter.Middleware).Post("/stats/page", visitHandler.RecordPage)
			// Frontend error reports → server log (rate-limited; no auth — errors
			// from anonymous citizens matter most).
			r.With(clientLogLimiter.Middleware).Post("/logs/client", handler.NewClientLogHandler().Log)
			r.Get("/stats/visitors", visitHandler.Stats)

			// Department catalog (PII-safe) + full department list & org structure.
			r.Get("/departments/catalog", departmentHandler.Catalog)
			r.Get("/departments/catalog/{slug}", departmentHandler.CatalogItem)
			r.Get("/departments", departmentHandler.List)
			// X1 cross-department interlink: assets a department owns or is
			// typed-linked to (docs/nrd-hrm-departmental-portals.md §3.1).
			r.Get("/departments/{slug}/assets", departmentHandler.Assets)
			// X2 workforce ownership: AIS (derived) + curated state/subordinate
			// cadre strength owned by a department (docs/nrd-hrm-departmental-portals.md §3.2).
			r.Get("/departments/{slug}/workforce", departmentHandler.Workforce)
			// One department's budget and spending: allocation, demands with heads
			// of department and major heads, announcements, schemes and the
			// official documents (Policy Note, demand books, CAG) that cover it.
			r.Get("/departments/{slug}/budget", departmentBudgetHandler.Department)
			// X3 eligibility registry: what it takes to hold a key post (recruitment
			// method, feeder post, qualifying service) — curated, cited, public
			// (docs/nrd-hrm-departmental-portals.md §3.2 item 2).
			r.Get("/cadre-posts", cadrePostHandler.List)
			r.Get("/cadre-posts/{id}", cadrePostHandler.Get)

			// District profiles — demographics, economy & famous places.
			r.Get("/districts", districtProfileHandler.List)
			r.Get("/districts/{slug}", districtProfileHandler.Get)
			r.Get("/districts/{slug}/representatives", constituencyHandler.Representatives)
			r.Get("/jurisdiction/districts/{districtID}/assembly-constituencies", constituencyHandler.ListByDistrict)
			// All assembly constituencies (for the report form's mandatory AC picker).
			r.Get("/assembly-constituencies", constituencyHandler.ListAll)
			// Assembly-constituency boundary polygons (GeoJSON) — primary layer on the issues map.
			// Accepts ?acNumber=N to return just one AC (per-constituency portal map).
			r.Get("/assembly-constituency-boundaries", tngisHandler.AssemblyConstituencyBoundaries)
			// Per-constituency portal resolve (subdomain slug -> AC identity + MLA + KPIs).
			r.Get("/constituency-portal/{slug}", constituencyPortalHandler.Resolve)
			// Live (admin-enabled) constituency portals — for the scope switcher.
			r.Get("/constituency-portals", constituencyPortalHandler.ListEnabled)
			// All parliamentary constituencies (for the admin MP-assignment picker).
			r.Get("/parliamentary-constituencies", constituencyHandler.ListAllPCs)

			// Government-progress reads (promises vs achievements).
			r.Get("/departments/{slug}/progress", progressHandler.DepartmentProgress)
			r.Get("/progress/scorecards", progressHandler.Scorecards)

			// Commitments status summary, department detail and explicit cross-register relationships.
			r.Get("/announcements/scorecard", announcementsHandler.Scorecard)
			r.Get("/announcements/departments/{slug}", announcementsHandler.Department)
			r.Get("/announcements/commitments", announcementsHandler.Commitments)
			r.Get("/announcements/watch-sources", commitmentWatchHandler.Sources)
			r.Get("/announcements/relationships", deliveryRelationshipHandler.List)

			// Hospitals directory (facilities & staff). Static path before {id}.
			r.Get("/hospitals", hospitalHandler.List)
			r.Get("/hospitals/stats", hospitalHandler.Stats)
			// Lean map markers for the public facilities layer (GIS).
			r.Get("/hospitals/points", hospitalHandler.Points)
			r.Get("/hospitals/{id}", hospitalHandler.Get)

			// Water assets (dams / reservoirs / tanks) — the PWD-domain public
			// registry. Static path before {id}.
			r.Get("/water-assets/points", waterAssetHandler.Points)
			r.Get("/water-assets/{id}", waterAssetHandler.Get)
			r.Get("/water-assets/{id}/storage-history", waterAssetHandler.StorageHistory)

			// Road assets (H&MP divisions + government minor ports).
			r.Get("/road-assets/points", roadAssetHandler.Points)
			r.Get("/road-assets/{id}", roadAssetHandler.Get)

			// Mineral assets (quarries / leases / DMF works) — the Natural
			// Resources-domain public registry. Static path before {id}.
			r.Get("/mineral-assets/points", mineralAssetHandler.Points)
			r.Get("/mineral-assets/{id}", mineralAssetHandler.Get)

			// Energy Department public transparency: grid KPIs + generation mix,
			// the power-source list, and the substation registry. Static paths
			// before {id}.
			r.Get("/energy/overview", energyHandler.Overview)
			r.Get("/energy/stats", energyHandler.Stats)
			r.Get("/energy/generation", energyHandler.Generation)
			r.Get("/energy/kpis/history", energyHandler.KPIHistory)
			r.Get("/energy/substations/points", energyHandler.SubstationPoints)
			r.Get("/energy/substations/most-loaded", energyHandler.MostLoadedSubstations)
			r.Get("/energy/substations/{id}", energyHandler.Substation)

			// Industries & Investment Observatory: district economy, agreement
			// conversion, industrial land, public constraints and source freshness.
			r.Get("/industries/overview", industryHandler.Overview)
			r.Get("/industries/structure", industryHandler.Structure)
			r.Get("/industries/districts", industryHandler.Districts)
			r.Get("/industries/mous", industryHandler.MOUs)
			r.Get("/industries/events", industryHandler.Events)
			r.Get("/industries/sites", industryHandler.Sites)
			r.Get("/industries/constraints", industryHandler.Constraints)
			r.Get("/industries/sources", industryHandler.Sources)

			// Display-only river/channel lines for map context (per district).
			r.Get("/geo/rivers", geoLayerHandler.Rivers)

			// Heritage layer — curated monuments & natural sites as a public GIS
			// layer (bounded catalog; static paths before {slug}).
			r.Get("/heritage/sites/points", heritageHandler.Points)
			r.Get("/heritage/sites", heritageHandler.List)
			r.Get("/heritage/summary", heritageHandler.Summary)
			r.Get("/heritage/sites/{slug}", heritageHandler.Get)
			r.Get("/heritage/sites/{slug}/nearby-issues", heritageHandler.NearbyIssues)
			r.Get("/heritage/sites/{slug}/visit", heritageHandler.Visit)
			r.Get("/heritage/trips", heritageHandler.Trips)
			r.Get("/heritage/trips/{slug}", heritageHandler.Trip)
			r.Get("/heritage/tours", heritageHandler.Tours)
			r.Get("/heritage/tours/fares", heritageHandler.TourFares)
			r.With(conditionLimiter.Middleware).Post("/heritage/sites/{slug}/condition", heritageHandler.RecordCondition)
			r.Get("/heritage/districts/{districtID}", heritageHandler.DistrictIdentity)

			// Who runs my ward now: councillors, and officers in charge.
			r.Get("/wards", wardHandler.Overview)
			r.Get("/wards/search", wardHandler.Search)
			r.Post("/wards/locate", wardHandler.Locate)
			r.Get("/wards/places/{slug}", wardHandler.Place)

			// Dam levels, from the Government's daily report.
			r.Get("/dams", damHandler.List)
			r.Get("/dams/{slug}", damHandler.Get)

			// Government jobs open now and the exams ahead.
			r.Get("/jobs", deps.jobs.List)
			r.Get("/exams", deps.jobs.Exams)
			r.Get("/careers", deps.jobs.Careers)

			// The benefits finder's questions and schemes; answers stay in the browser.
			r.Get("/benefits", handler.Benefits)

			// My Area: a district's news, and following it without an account.
			r.Get("/areas/{district}", areaHandler.Area)
			r.Get("/area-alerts/key", areaHandler.AlertsKey)
			r.With(followLimiter.Middleware).Put("/area-alerts", areaHandler.SetAlerts)
			r.With(followLimiter.Middleware).Delete("/web-push", deviceHandler.UnregisterWeb)
			r.With(followLimiter.Middleware).Post("/area-follows", areaHandler.Follow)
			r.With(followLimiter.Middleware).Delete("/area-follows", areaHandler.Unfollow)

			// Government schemes — public directory seeded from the Budget Citizen's Guide.
			r.Get("/schemes", schemeHandler.List)
			r.Get("/schemes/{slug}", schemeHandler.Get)

			// State budget — consolidated public dashboard + per-department lines.
			r.Get("/budget/transparency", budgetTransparencyHandler.Transparency)
			r.Get("/budget/sources", budgetTransparencyHandler.Sources)
			r.Get("/budget/demands", budgetTransparencyHandler.Demands)
			r.Get("/budget/demands/{demandNo}", budgetTransparencyHandler.Demand)
			r.Get("/budget/monthly-actuals", budgetTransparencyHandler.MonthlyActuals)
			r.Get("/budget/appropriation-accounts", handler.AppropriationAccounts)
			r.Get("/budget/central-funds", budgetTransparencyHandler.CentralFunds)
			r.Get("/budget/state-comparison", handler.StateComparison)
			r.Get("/budget/scheme-districts/{scheme}", handler.SchemeDistricts)
			r.Get("/budget/source-index", departmentBudgetHandler.SourceIndex)
			r.Get("/budget/downloads/{file}", departmentBudgetHandler.Download)
			r.Get("/budget/revisions", budgetTransparencyHandler.Transparency)
			r.Get("/budget/announcements", budgetTransparencyHandler.Announcements)
			r.Get("/budget/works", budgetTransparencyHandler.Works)
			r.Get("/budget/works-books", budgetTransparencyHandler.WorksBooks)
			r.Get("/budget/delivery", budgetTransparencyHandler.Delivery)
			r.Get("/budget/districts", budgetTransparencyHandler.Districts)
			r.Get("/budget/districts/{slug}", budgetTransparencyHandler.District)
			r.Get("/budget", budgetHandler.Overview)
			r.Get("/budget/years", budgetHandler.Years)
			r.Get("/budget/current-year", budgetHandler.CurrentYear)
			r.Get("/budget/analysis", budgetHandler.Analysis)
			r.Get("/budget/departments/{slug}", budgetHandler.Department)
			// Allocated-vs-committed accountability (announcement budgets per year).
			r.Get("/budget/departments/{slug}/accountability", deptHandler.GetAccountability)
			// Live updates — Server-Sent Events stream, pushes on every budget change.
			r.Get("/budget/stream", budgetHandler.Stream)

			// Right-to-Service status of a grievance (public, read-only).
			r.Get("/issues/{id}/service-status", serviceHandler.GetStatus)

			// Makkal Arangam — public reads (ideas + consultations).
			r.Get("/proposals", participationHandler.ListProposals)
			r.Get("/petitions", participationHandler.ListPetitions)
			r.Get("/petitions/topics", participationHandler.PetitionTopics)
			r.Get("/petitions/{id}", participationHandler.GetPetition)
			r.Get("/petitions/{id}/x", socialHandler.PetitionPost)
			// The information page under a petition: who decides, official records, related.
			r.Get("/petitions/{id}/context", participationHandler.PetitionContext)
			r.Get("/consultations", participationHandler.ListConsultations)
			r.Get("/consultations/{id}", participationHandler.GetConsultation)

			// Revenue jurisdiction hierarchy (district → division → taluk → village).
			r.Get("/jurisdiction/summary", jurisdictionHandler.Summary)
			r.Get("/jurisdiction/districts", jurisdictionHandler.ListDistricts)
			r.Get("/jurisdiction/districts/{districtID}/revenue-divisions", jurisdictionHandler.ListRevenueDivisions)
			r.Get("/jurisdiction/districts/{districtID}/taluks", jurisdictionHandler.ListTaluks)
			r.Get("/jurisdiction/taluks/{talukID}/villages", jurisdictionHandler.ListVillages)
			r.Get("/jurisdiction/search", jurisdictionHandler.Search)
			// Urban local bodies + their wards, by fuzzy name (the ward-scoped
			// responsible-official picker).
			r.Get("/jurisdiction/local-bodies", jurisdictionHandler.SearchLocalBodies)

			// Government office locations (Collectorate, department HQ, Tahsildar, VAO count).
			r.Get("/offices/summary", officeHandler.Summary)
			r.Get("/offices/points", officeHandler.Points)
			r.Get("/jurisdiction/districts/{districtID}/offices", officeHandler.ListByDistrict)
			r.Get("/jurisdiction/taluks/{talukID}/village-boundaries", tngisHandler.VillageBoundaries)

			// Cabinet ministers, constitutional heads & revenue officials.
			r.Get("/government/officials", governmentHandler.ListOfficials)
			r.Get("/government/officials/{id}", governmentHandler.GetOfficial)
			r.Get("/directory/collectors", directoryHandler.ListCollectors)
			r.Get("/directory/heads", directoryHandler.ListHeads)
			r.Get("/directory/division-officers", directoryHandler.ListDivisionOfficers)

			// Live official contacts (phone / email) from the government source.
			r.With(liveContactsLimiter.Middleware).Get("/contacts/police-units/{id}", liveContactsHandler.PoliceUnit)
			r.With(liveContactsLimiter.Middleware).Get("/contacts/collectors/{districtId}", liveContactsHandler.Collector)
			r.With(liveContactsLimiter.Middleware).Get("/contacts/departments/{slug}", liveContactsHandler.Department)

			// AIS officers roster + post mappings (read).
			r.Get("/ais-officers", aisOfficerHandler.List)
			r.Get("/ais-officers/{id}", aisOfficerHandler.Get)
			r.Get("/officer-assignments", aisOfficerHandler.ListAssignments)

			// Police units (district / city / special) + officers (read).
			r.Get("/police", policeHandler.List)
			// First-class police stations (mappable, linkable). List/search/nearest + detail.
			r.Get("/police/stations", policeHandler.Stations)
			// Lean map markers for the public facilities layer (GIS). Static path before {id}.
			r.Get("/police/stations/points", policeHandler.StationPoints)
			r.Get("/police/stations/{id}", policeHandler.Station)
			// Police office (unit) detail — officers, jurisdiction, station count.
			r.Get("/police/units/{id}", policeHandler.Unit)
			// Curated specialised wings + separate directorates (DVAC, Singappenn Padai…).
			r.Get("/police/wings", policeHandler.Wings)
			r.Get("/police/structure", policeHandler.Structure)
			r.Get("/police/structure/{slug}", policeHandler.StructureNode)
			r.Get("/jurisdiction/districts/{districtID}/police", policeHandler.ByDistrict)
			r.Get("/jurisdiction/districts/{districtID}/police-stations", policeHandler.StationsByDistrict)
		})

		// Government-progress editing — admin only.
		r.Group(func(r chi.Router) {
			r.Use(middleware.Timeout(30 * time.Second))
			r.Use(auth.Authenticate(tokens))
			r.Use(auth.RequireRoles("admin"))
			r.Use(auditMW)
			r.Post("/progress/commitments", progressHandler.CreateCommitment)
			r.Put("/progress/commitments/{id}", progressHandler.UpdateCommitment)
			r.Delete("/progress/commitments/{id}", progressHandler.DeleteCommitment)
			r.Post("/progress/achievements", progressHandler.CreateAchievement)
			r.Put("/progress/achievements/{id}", progressHandler.UpdateAchievement)
			r.Delete("/progress/achievements/{id}", progressHandler.DeleteAchievement)
		})

		// Sync endpoints scrape external tn.gov.in / NIC pages: longer timeout.
		// Admin-only: these trigger expensive external scrapes that overwrite local
		// reference data, so a signed-in citizen must not be able to run them.
		r.Group(func(r chi.Router) {
			r.Use(middleware.Timeout(180 * time.Second))
			r.Use(auth.Authenticate(tokens))
			r.Use(auth.RequireRoles("admin"))
			r.Use(auditMW)
			r.Post("/government/sync", governmentHandler.SyncOfficials)
			r.Post("/ais-officers/reconcile", aisOfficerHandler.Reconcile)
			r.Post("/departments/sync-secretaries", departmentHandler.SyncSecretaries)
			r.Post("/departments/sync-officers", directoryHandler.SyncOfficers)
			r.Post("/directory/sync", directoryHandler.SyncAll)
			r.Post("/directory/revenue-officials/sync", directoryHandler.SyncRevenueOfficials)
			r.Post("/elections/sync-mlas", constituencyHandler.SyncMLAs)
			r.Post("/elections/sync-mps", constituencyHandler.SyncMPs)
			// Police officer sync — scrapes tnpolice.gov.in for SP/IGP/ADGP names.
			r.Post("/police/sync", policeHandler.SyncPolice)
			r.Post("/police/reconcile", policeHandler.Reconcile)
			// Police station directory refresh — OpenStreetMap (bundled fallback).
			r.Post("/police/stations/sync", policeHandler.SyncStations)
			// Full police sync: units+officers → stations → reconcile officers↔stations.
			r.Post("/police/sync-all", policeHandler.SyncAll)
			// Hospital importers — official-source ingestion, idempotent upserts.
			// DME: government medical colleges & teaching hospitals (bilingual).
			r.Post("/hospitals/import", hospitalHandler.ImportDME)
			// Source-owned industry datasets. UDYAM requires DATA_GOV_IN_API_KEY;
			// SIPCOT refreshes the public land-details table. Neither publishes MoUs.
			r.Post("/admin/industries/sync/udyam", industryHandler.AdminSyncUDYAM)
			r.Post("/admin/industries/sync/sipcot", industryHandler.AdminSyncSIPCOT)
			// HRM refresh sync (docs/nrd-hrm-departmental-portals.md §3.2, part C):
			// IPS/IFS current postings + any department's staff-strength page, from
			// hosts reachable only from the deployed server (IAS + Forest are
			// already covered by the committed hrmdata seed at boot).
			r.Post("/admin/sync/ais-officers", hrmSyncHandler.SyncAISOfficers)
			r.Post("/admin/sync/staff-strength", hrmSyncHandler.SyncStaffStrength)
		})

		// TNGIS GIS ingestion scrapes large boundary payloads: longer timeout.
		// Admin-only for the same reason as the sync group above.
		r.Group(func(r chi.Router) {
			r.Use(middleware.Timeout(300 * time.Second))
			r.Use(auth.Authenticate(tokens))
			r.Use(auth.RequireRoles("admin"))
			r.Post("/tngis/sync", tngisHandler.Sync)
			r.Post("/tngis/sync/villages", tngisHandler.SyncAllVillages)
			r.Post("/tngis/sync/villages/{districtID}", tngisHandler.SyncDistrictVillages)
			r.Post("/tngis/sync/water-assets", waterAssetHandler.Sync)
			r.Post("/tngis/sync/road-assets", roadAssetHandler.Sync)
			r.Post("/tngis/sync/substations", energyHandler.Sync)
			// Offline substation ingestion from the bundled snapshot — for
			// deployments the TNGIS GeoServer is unreachable from.
			r.Post("/admin/import/substations", energyHandler.ImportSubstations)
			r.Post("/tngis/sync/rivers", geoLayerHandler.SyncRivers)
			// CEA power-station register (non-TNGIS): import the CEA station list
			// (embedded, or a live CSV via CEA_STATIONS_URL) as the authoritative
			// generation set, superseding the curated seed.
			r.Post("/admin/import/cea-generation", energyHandler.ImportCEA)
		})
	})

	return r
}

// socialPublicBase is the canonical origin used in X post links and share
// cards. It must be a bare HTTPS origin; anything else falls back to prod.
func socialPublicBase() string {
	base := strings.TrimRight(os.Getenv("SOCIAL_PUBLIC_BASE_URL"), "/")
	u, err := url.Parse(base)
	if base == "" || err != nil || u.Scheme != "https" || u.Host == "" || u.Path != "" || u.RawQuery != "" || u.User != nil {
		if base != "" {
			log.Printf("SOCIAL_PUBLIC_BASE_URL %q is not a bare https origin; using https://nammatn.in", base)
		}
		return "https://nammatn.in"
	}
	return base
}

// runIssueMediaReconcile moves report photos into the bucket their visibility
// calls for: at boot, then every 15 minutes (retries any move that failed).
func runIssueMediaReconcile(ctx context.Context, issues *store.IssueStore) {
	t := time.NewTicker(15 * time.Minute)
	defer t.Stop()
	for {
		rctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
		n, err := issues.ReconcileIssueMedia(rctx)
		cancel()
		if err != nil {
			slog.Warn("issue media reconcile", "reports", n, "err", err)
		} else if n > 0 {
			slog.Info("issue media reconcile", "reports", n)
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}
