package store

import (
	"context"
	"log"
	"time"

	"nammatn/backend/internal/push"
)

// This file is the async half of the notification pipeline. Emitting a
// notification is decoupled from the request that triggered it in two places:
//
//  1. Fan-out queue — notifyIssue/notifyReporter hand a job to an in-process
//     channel drained by a small worker pool, so a civic action never blocks on
//     the (batched) notification write.
//  2. Push pool + scanner — new rows are mirrored to APNs, FCM and Web Push by a bounded pool,
//     and a durable scanner re-drives 'pending' rows (retry/backoff + recovery
//     after a restart), so a transient provider failure or a mid-fan-out crash
//     never silently drops a push.
//
// Everything is nil/'' guarded and tied to a lifecycle context so a graceful
// shutdown drains cleanly.

const (
	fanoutWorkers = 4
	fanoutBuffer  = 2048
	pushWorkers   = 12
	pushBuffer    = 4096

	// pushScanInterval is how often the durable scanner looks for 'pending' rows
	// that are due (fresh inserts, retries, or restart orphans).
	pushScanInterval = 30 * time.Second
	// pushImmediateDelay stamps a freshly-inserted row's push_next_at slightly
	// past one scan interval, so the immediate hand-off owns the first attempt and
	// the scanner only steps in if that attempt never lands (e.g. a crash).
	pushImmediateDelay = 40 * time.Second
	// pushMaxAttempts caps retries before a row is marked 'failed'.
	pushMaxAttempts = 6
	pushScanBatch   = 500
)

// fanoutJob is a queued fan-out: deliver `in` to every recipient.
type fanoutJob struct {
	recipients []string
	in         NotifyInput
	done       func(error) // optional: told once the rows are written, or why not
}

// pushJob is a queued push mirror for one already-inserted notification row.
type pushJob struct {
	notifID int64
	userID  string
	msg     pushMessage
}

// pushMessage is the resolved payload plus the metadata the scanner needs to
// rebuild it. (We keep the push.Message construction in buildPushMessage.)
type pushMessage struct {
	ntype      string
	issueID    int
	entityType string
	entityID   int
	title      string
	body       string
	titleTa    string
	bodyTa     string
	sensitive  bool
}

// Start launches the fan-out worker pool + push retry scanner. Call once at
// startup (after SetPush). Idempotent. The workers live until Close.
func (s *NotificationStore) Start() {
	s.startOnce.Do(func() {
		s.ingest = make(chan fanoutJob, fanoutBuffer)
		for i := 0; i < fanoutWorkers; i++ {
			s.wg.Add(1)
			go s.fanoutWorker()
		}
		// The scanner only matters when a push transport is live.
		if s.pusher != nil && s.pusher.Enabled() && s.devices != nil {
			s.startPushPool()
			s.wg.Add(1)
			go s.pushScanner()
		}
	})
}

// startPushPool spins up the bounded push worker pool. Safe to call from either
// SetPush (so direct Emit works in tests without Start) or Start; runs once.
func (s *NotificationStore) startPushPool() {
	s.pushOnce.Do(func() {
		s.pushCh = make(chan pushJob, pushBuffer)
		for i := 0; i < pushWorkers; i++ {
			s.wg.Add(1)
			go s.pushWorker()
		}
	})
}

// Close stops all workers and waits for in-flight work to drain. Call on
// graceful shutdown.
func (s *NotificationStore) Close() {
	s.closeOnce.Do(func() {
		s.cancel()
		s.wg.Wait()
	})
}

// EnqueueMany queues an async fan-out to many recipients. Non-blocking: if the
// queue is full or the workers were never started, it falls back to a
// synchronous emit so a notification is never dropped.
func (s *NotificationStore) EnqueueMany(recipients []string, in NotifyInput) {
	s.EnqueueManyThen(recipients, in, nil)
}

// EnqueueManyThen is EnqueueMany for a caller that must not lose a notice: done
// (if not nil) is called with the result of the write. It is not called for a
// job still queued at shutdown.
func (s *NotificationStore) EnqueueManyThen(recipients []string, in NotifyInput, done func(error)) {
	select {
	case s.ingest <- fanoutJob{recipients: recipients, in: in, done: done}:
	default:
		err := s.EmitMany(s.workerCtx, recipients, in)
		if done != nil {
			done(err)
		}
	}
}

// EnqueueOne queues an async fan-out to a single recipient.
func (s *NotificationStore) EnqueueOne(in NotifyInput) {
	s.EnqueueMany([]string{in.RecipientID}, in)
}

func (s *NotificationStore) fanoutWorker() {
	defer s.wg.Done()
	for {
		select {
		case <-s.workerCtx.Done():
			return
		case job := <-s.ingest:
			err := s.EmitMany(s.workerCtx, job.recipients, job.in)
			if err != nil {
				log.Printf("notify: fan-out emit: %v", err)
			}
			if job.done != nil {
				job.done(err)
			}
		}
	}
}

// initialPushState decides how a freshly-inserted row is stamped for push: when
// a transport is live it is 'pending' (drained now, scanner as backstop);
// otherwise 'skipped' so the scanner never revisits it.
func (s *NotificationStore) initialPushState() (string, any) {
	if s.pusher != nil && s.pusher.Enabled() && s.devices != nil {
		return "pending", time.Now().Add(pushImmediateDelay)
	}
	return "skipped", nil
}

// enqueuePush hands a new row's push mirror to the pool (or, if the pool is
// unavailable, a one-off goroutine) so the very first attempt is immediate.
func (s *NotificationStore) enqueuePush(notifID int64, userID string, msg pushMessage) {
	if s.pusher == nil || s.devices == nil || !s.pusher.Enabled() || userID == "" {
		return
	}
	job := pushJob{
		notifID: notifID,
		userID:  userID,
		msg:     msg,
	}
	select {
	case s.pushCh <- job:
	default:
		go s.deliverPush(job)
	}
}

func (s *NotificationStore) pushWorker() {
	defer s.wg.Done()
	for {
		select {
		case <-s.workerCtx.Done():
			return
		case job := <-s.pushCh:
			s.deliverPush(job)
		}
	}
}

// deliverPush sends one row's alert to the recipient's devices, pruning tokens
// the provider rejects and scheduling a retry on a transient failure.
func (s *NotificationStore) deliverPush(job pushJob) {
	ctx, cancel := context.WithTimeout(s.workerCtx, 15*time.Second)
	defer cancel()

	tokens, err := s.devices.TokensForUser(ctx, job.userID)
	if err != nil {
		s.schedulePushRetry(ctx, job.notifID)
		return
	}
	if len(tokens) == 0 {
		s.markPush(ctx, job.notifID, "sent") // nothing to deliver to — terminal
		return
	}
	transient := false
	for _, res := range s.sendLocalized(ctx, tokens, job.msg) {
		switch {
		case res.Invalid:
			if err := s.devices.Prune(ctx, res.Token); err != nil {
				log.Printf("push: prune token: %v", err)
			}
		case res.Permanent:
			log.Printf("push: refused: %v", res.Err)
		case res.Err != nil && !res.OK:
			transient = true
		}
	}
	if transient {
		s.schedulePushRetry(ctx, job.notifID)
		return
	}
	s.markPush(ctx, job.notifID, "sent")
}

func (s *NotificationStore) markPush(ctx context.Context, notifID int64, state string) {
	if _, err := s.pool.Exec(ctx,
		`UPDATE notifications SET push_state = $2 WHERE id = $1`, notifID, state); err != nil {
		log.Printf("push: mark %s: %v", state, err)
	}
}

// schedulePushRetry bumps the attempt count and pushes push_next_at out with
// exponential backoff (30s·2^n, capped at 30m), giving up as 'failed' at the cap.
func (s *NotificationStore) schedulePushRetry(ctx context.Context, notifID int64) {
	if _, err := s.pool.Exec(ctx, `
		UPDATE notifications SET
			push_attempts = push_attempts + 1,
			push_state    = CASE WHEN push_attempts + 1 >= $2 THEN 'failed' ELSE 'pending' END,
			push_next_at  = now() + (LEAST(30 * power(2, push_attempts)::int, 1800) * interval '1 second')
		WHERE id = $1`, notifID, pushMaxAttempts); err != nil {
		log.Printf("push: schedule retry: %v", err)
	}
}

// pushScanner periodically re-drives 'pending' rows that are due: first-attempt
// orphans left by a restart, and backoff retries. It is the durability backstop
// behind the immediate hand-off.
func (s *NotificationStore) pushScanner() {
	defer s.wg.Done()
	t := time.NewTicker(pushScanInterval)
	defer t.Stop()
	s.scanPending() // recover anything left pending across a restart
	for {
		select {
		case <-s.workerCtx.Done():
			return
		case <-t.C:
			s.scanPending()
		}
	}
}

func (s *NotificationStore) scanPending() {
	ctx, cancel := context.WithTimeout(s.workerCtx, 10*time.Second)
	defer cancel()
	rows, err := s.pool.Query(ctx, `
		SELECT id, user_id::text, type, COALESCE(issue_id,0), entity_type, COALESCE(entity_id,0), title, COALESCE(body,''), COALESCE(title_ta,''), COALESCE(body_ta,''), sensitive
		FROM notifications
		WHERE push_state = 'pending' AND (push_next_at IS NULL OR push_next_at <= now())
		ORDER BY push_next_at NULLS FIRST
		LIMIT $1`, pushScanBatch)
	if err != nil {
		log.Printf("push: scan pending: %v", err)
		return
	}
	var jobs []pushJob
	for rows.Next() {
		var j pushJob
		var m pushMessage
		if err := rows.Scan(&j.notifID, &j.userID, &m.ntype, &m.issueID, &m.entityType, &m.entityID, &m.title, &m.body, &m.titleTa, &m.bodyTa, &m.sensitive); err != nil {
			log.Printf("push: scan row: %v", err)
			continue
		}
		j.msg = m
		jobs = append(jobs, j)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		log.Printf("push: scan rows: %v", err)
	}
	for _, j := range jobs {
		select {
		case s.pushCh <- j:
		case <-s.workerCtx.Done():
			return
		}
	}
}

// sendLocalized delivers one notification, giving Tamil-locale devices the Tamil
// copy when the row has one and everyone else the English copy. Tokens are
// grouped so each language is one Send call.
func (s *NotificationStore) sendLocalized(ctx context.Context, tokens []push.Token, m pushMessage) []push.Result {
	var en, ta []push.Token
	for _, t := range tokens {
		if t.Locale == "ta" && m.titleTa != "" {
			ta = append(ta, t)
		} else {
			en = append(en, t)
		}
	}
	var out []push.Result
	if len(en) > 0 {
		out = append(out, s.pusher.Send(ctx, en, buildPushMessage(m))...)
	}
	if len(ta) > 0 {
		tm := m
		tm.title = m.titleTa
		if m.bodyTa != "" {
			tm.body = m.bodyTa
		}
		out = append(out, s.pusher.Send(ctx, ta, buildPushMessage(tm))...)
	}
	return out
}
