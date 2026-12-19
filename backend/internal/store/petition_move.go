package store

// Moving a petition to "Report an issue". A post about a problem at one place
// (a pothole, a broken streetlight, a blocked drain) belongs on the issue
// tracker, where it gets a category, a place and the department that fixes it.
// An admin moves it: the report is created under the author's own account, the
// petition is hidden with the reason "place_problem" and keeps a link to the
// report, and the author is told where it went. Nothing is deleted. Publishing
// the petition again undoes the hide; the report stays the author's.

import (
	"context"
	"errors"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
)

// PetitionMoveInput is what the admin chooses for the new report. Empty fields
// fall back to the petition's own title, district and area.
type PetitionMoveInput struct {
	CategorySlug string `json:"categorySlug"`
	DistrictID   *int   `json:"districtId"`
	LocationText string `json:"locationText"`
	Title        string `json:"title"`
}

// PetitionMoveSource is the petition a report is made from.
type PetitionMoveSource struct {
	ID           int
	Title, Body  string
	AuthorID     string
	ReporterName string // the label the petition showed: first name + district
	DistrictID   int
	Area         string
	MovedIssueID *int
}

// PetitionMoveIdempotencyKey keys the report a petition becomes, so a retried
// move returns the same report instead of a second one.
func PetitionMoveIdempotencyKey(id int) string {
	return "petition-move-" + strconv.Itoa(id)
}

// PetitionMoveSource reads what a report needs from a petition, and checks it
// can still be moved.
func (s *ParticipationStore) PetitionMoveSource(ctx context.Context, id int) (*PetitionMoveSource, error) {
	var (
		src                                  PetitionMoveSource
		visibility, displayName              string
		profile, profileLocal, pName, pLocal string
		districtID                           *int
	)
	err := s.pool.QueryRow(ctx, `SELECT p.id, p.title, p.body, COALESCE(p.author_user_id::text,''),
		COALESCE(u.display_name,''), COALESCE(ud.name,''), COALESCE(ud.name_local,''),
		COALESCE(pd.name,''), COALESCE(pd.name_local,''),
		p.district_id, p.area, p.visibility, p.moved_issue_id
		FROM proposals p
		LEFT JOIN users u ON u.id = p.author_user_id
		LEFT JOIN districts ud ON ud.id = u.district_id
		LEFT JOIN districts pd ON pd.id = p.district_id
		WHERE p.id = $1`, id).Scan(&src.ID, &src.Title, &src.Body, &src.AuthorID,
		&displayName, &profile, &profileLocal, &pName, &pLocal,
		&districtID, &src.Area, &visibility, &src.MovedIssueID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if visibility == "merged" {
		return nil, ErrPetitionMerged
	}
	if districtID != nil {
		src.DistrictID = *districtID
	}
	label := PublicAuthorLabel(displayName, LabelDistrict{profile, profileLocal}, LabelDistrict{pName, pLocal})
	src.ReporterName = label.Name
	return &src, nil
}

// PetitionMoveIssue builds the report for a petition from the admin's choices.
func PetitionMoveIssue(src *PetitionMoveSource, in PetitionMoveInput) (CreateIssueInput, error) {
	out := CreateIssueInput{
		Title:          strings.TrimSpace(in.Title),
		Description:    src.Body,
		CategorySlug:   strings.TrimSpace(in.CategorySlug),
		DistrictID:     src.DistrictID,
		LocationText:   strings.TrimSpace(in.LocationText),
		ReporterID:     src.AuthorID,
		ReporterName:   src.ReporterName,
		IsPublic:       !SensitiveCategory(strings.TrimSpace(in.CategorySlug)),
		IdempotencyKey: PetitionMoveIdempotencyKey(src.ID),
	}
	if out.CategorySlug == "" {
		return out, PetitionInputError("categorySlug is required")
	}
	if out.Title == "" {
		out.Title = src.Title
	}
	if len([]rune(out.Title)) > 200 {
		return out, PetitionInputError("title must be at most 200 characters")
	}
	if in.DistrictID != nil {
		if *in.DistrictID <= 0 {
			return out, PetitionInputError("districtId must be positive")
		}
		out.DistrictID = *in.DistrictID
	}
	if out.LocationText == "" {
		out.LocationText = src.Area
	}
	if len([]rune(out.LocationText)) > 300 {
		return out, PetitionInputError("locationText must be at most 300 characters")
	}
	if out.DistrictID == 0 && out.LocationText == "" {
		return out, PetitionInputError("choose a district or write where the problem is")
	}
	if strings.TrimSpace(out.Description) == "" {
		out.Description = out.Title
	}
	return out, nil
}

// FinishPetitionMove hides the petition as a place problem and links it to the
// report it became. Repeating it for the same report changes nothing.
func (s *ParticipationStore) FinishPetitionMove(ctx context.Context, id, issueID int, actorID string) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	locked, err := lockPetitions(ctx, tx, id)
	if err != nil {
		return err
	}
	p, ok := locked[id]
	if !ok {
		return ErrNotFound
	}
	if p.visibility == "merged" {
		return ErrPetitionMerged
	}
	var moved *int
	if err := tx.QueryRow(ctx, `SELECT moved_issue_id FROM proposals WHERE id = $1`, id).Scan(&moved); err != nil {
		return err
	}
	if moved != nil && *moved == issueID && p.visibility == "hidden" {
		return nil
	}
	if _, err := tx.Exec(ctx, `UPDATE proposals SET visibility = 'hidden', hidden_reason = 'place_problem',
		reviewed_at = CASE WHEN hidden_reason = 'review' THEN now() ELSE reviewed_at END,
		moved_issue_id = $2, updated_at = now() WHERE id = $1`, id, issueID); err != nil {
		return err
	}
	// Moving answers any open reports about the petition.
	if _, err := tx.Exec(ctx, `UPDATE content_flags SET status = $2
		WHERE target_type = 'proposal' AND target_id = $1 AND status = 'open'`,
		strconv.Itoa(id), FlagStatusHidden); err != nil {
		return err
	}
	if err := logPetitionAction(ctx, tx, id, "move_to_report", "place_problem",
		map[string]any{"issueId": issueID, "was": p.visibility}, actorID); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	s.notifyMoved(ctx, id, issueID, actorID)
	return nil
}

// notifyMoved tells the author their petition is now a report; the notice
// opens the report.
func (s *ParticipationStore) notifyMoved(ctx context.Context, id, issueID int, actorID string) {
	if s.notifier == nil {
		return
	}
	ctx = context.WithoutCancel(ctx)
	p, err := s.petitionNotice(ctx, id)
	if err != nil || p.authorID == "" {
		return
	}
	s.notifier.EnqueueMany([]string{p.authorID}, NotifyInput{
		ActorID: actorID, Type: "petition_moved", IssueID: issueID,
		Title: "Your petition is now a report", TitleTa: "உங்கள் மனு இப்போது ஒரு புகாராக உள்ளது",
		Body:   "“" + p.title + "” is about a problem at a place, so we moved it to Report an issue, where the department that fixes it can see it. Open it to follow its progress.",
		BodyTa: "“" + p.title + "” ஓர் இடத்தில் உள்ள பிரச்சினை பற்றியது; எனவே அதைச் சரிசெய்யும் துறை பார்க்கும் வகையில் “புகார் செய்” பகுதிக்கு மாற்றினோம். அதன் முன்னேற்றத்தைப் பார்க்க அதைத் திறக்கவும்.",
	})
}
