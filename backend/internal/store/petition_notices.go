package store

// Petition notices. They are sent after the change commits, and a failure is
// logged rather than undoing it. No notice is sent for a single signature.

import (
	"context"
	"log"
	"strconv"

	"github.com/jackc/pgx/v5"
)

const petitionEntity = "petition"

// SetNotifier turns on petition notices; without it none are sent.
func (s *ParticipationStore) SetNotifier(n *NotificationStore) { s.notifier = n }

type petitionNotice struct {
	title, visibility, status, authorID string
	signatures                          int
}

// noticeTitle is a title fit for a notification: contact details masked first,
// then shortened.
func noticeTitle(title string) string {
	r := []rune(MaskContactDetails(title))
	if len(r) > 90 {
		return string(r[:89]) + "…"
	}
	return string(r)
}

func (s *ParticipationStore) petitionNotice(ctx context.Context, id int) (petitionNotice, error) {
	var n petitionNotice
	var response string
	err := s.pool.QueryRow(ctx, `SELECT title, visibility, status, response,
		COALESCE(author_user_id::text,''), upvotes FROM proposals WHERE id = $1`, id).
		Scan(&n.title, &n.visibility, &n.status, &response, &n.authorID, &n.signatures)
	n.title = noticeTitle(n.title)
	n.status = petitionDisplayStatus(n.visibility, n.status, response, nil)
	return n, err
}

// petitionAudience is the author and everyone who signed.
func (s *ParticipationStore) petitionAudience(ctx context.Context, id int) ([]string, error) {
	rows, err := s.pool.Query(ctx, `SELECT user_id::text FROM proposal_votes WHERE proposal_id = $1
		UNION SELECT author_user_id::text FROM proposals WHERE id = $1 AND author_user_id IS NOT NULL`, id)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}

// notifyMilestone goes to everyone, including whoever signed last.
func (s *ParticipationStore) notifyMilestone(ctx context.Context, id int) {
	if s.notifier == nil {
		return
	}
	ctx = context.WithoutCancel(ctx)
	p, err := s.petitionNotice(ctx, id)
	if err != nil {
		log.Printf("petitions: milestone notice %d: %v", id, err)
		return
	}
	to, err := s.petitionAudience(ctx, id)
	if err != nil {
		log.Printf("petitions: milestone notice %d: %v", id, err)
		return
	}
	s.notifier.EnqueueMany(to, milestoneNotice(id, p.title, p.signatures, p.status))
}

func milestoneNotice(id int, title string, signatures int, status string) NotifyInput {
	n := strconv.Itoa(signatures)
	people, peopleTa := n+" people signed.", n+" பேர் கையெழுத்திட்டுள்ளனர்."
	if signatures == 1 {
		people, peopleTa = "1 person signed.", "1 நபர் கையெழுத்திட்டுள்ளார்."
	}
	in := NotifyInput{
		Type: "petition_milestone", EntityType: petitionEntity, EntityID: id,
		Title: "Goal reached: " + title, TitleTa: "இலக்கு எட்டப்பட்டது: " + title,
		Body:   people + " It reached a NammaTN community goal. Nothing is sent to the Government — you can post it on X.",
		BodyTa: peopleTa + " இது நம்ம TN சமூக இலக்கை எட்டியது. அரசுக்கு எதுவும் அனுப்பப்படுவதில்லை — இதை X-இல் பதிவிடலாம்.",
	}
	// An answered petition gets plainer news.
	if status == PetitionReplied || status == PetitionAccepted {
		in.Title, in.TitleTa = "More signatures: "+title, "மேலும் கையெழுத்துகள்: "+title
		in.Body, in.BodyTa = people+" You can post it on X.", peopleTa+" இதை X-இல் பதிவிடலாம்."
	}
	return in
}

func (s *ParticipationStore) notifyReply(ctx context.Context, id int, status, actorID string) {
	if s.notifier == nil {
		return
	}
	ctx = context.WithoutCancel(ctx)
	p, err := s.petitionNotice(ctx, id)
	if err != nil {
		log.Printf("petitions: reply notice %d: %v", id, err)
		return
	}
	to, err := s.petitionAudience(ctx, id)
	if err != nil {
		log.Printf("petitions: reply notice %d: %v", id, err)
		return
	}
	body, bodyTa := "A reply was recorded.", "ஒரு பதில் பதிவு செய்யப்பட்டுள்ளது."
	switch status {
	case "accepted":
		body, bodyTa = "It was marked as accepted.", "இது ஏற்கப்பட்டதாகக் குறிக்கப்பட்டுள்ளது."
	case "implemented":
		body, bodyTa = "It was marked as implemented.", "இது செயல்படுத்தப்பட்டதாகக் குறிக்கப்பட்டுள்ளது."
	case "declined":
		body, bodyTa = "It was marked as declined.", "இது நிராகரிக்கப்பட்டதாகக் குறிக்கப்பட்டுள்ளது."
	}
	s.notifier.EnqueueMany(to, NotifyInput{
		ActorID: actorID, Type: "petition_reply", EntityType: petitionEntity, EntityID: id,
		Title: "Reply recorded: " + p.title, TitleTa: "பதில் பதிவாகியுள்ளது: " + p.title,
		Body: body + " Open the petition to read it.", BodyTa: bodyTa + " படிக்க மனுவைத் திறக்கவும்.",
	})
}

// notifyHidden tells the author why their petition is hidden. A post held for
// review was never public, so it is told it was not published.
func (s *ParticipationStore) notifyHidden(ctx context.Context, id int, reason string, fromReview bool, actorID string) {
	if s.notifier == nil {
		return
	}
	ctx = context.WithoutCancel(ctx)
	p, err := s.petitionNotice(ctx, id)
	if err != nil {
		log.Printf("petitions: hidden notice %d: %v", id, err)
		return
	}
	if p.authorID == "" {
		return
	}
	why := petitionHiddenText[reason]
	title, titleTa := "Your petition is no longer public", "உங்கள் மனு இனி பொதுவில் காட்டப்படாது"
	if fromReview {
		title, titleTa = "Your petition was not published", "உங்கள் மனு வெளியிடப்படவில்லை"
	}
	s.notifier.EnqueueMany([]string{p.authorID}, NotifyInput{
		ActorID: actorID, Type: "petition_hidden", EntityType: petitionEntity, EntityID: id,
		Title: title, TitleTa: titleTa,
		Body: "“" + p.title + "”: " + why.en, BodyTa: "“" + p.title + "”: " + why.ta,
	})
}

// notifyPublished tells the author that a post held for review is now public.
func (s *ParticipationStore) notifyPublished(ctx context.Context, id int, actorID string) {
	if s.notifier == nil {
		return
	}
	ctx = context.WithoutCancel(ctx)
	p, err := s.petitionNotice(ctx, id)
	if err != nil {
		log.Printf("petitions: published notice %d: %v", id, err)
		return
	}
	if p.authorID == "" {
		return
	}
	s.notifier.EnqueueMany([]string{p.authorID}, NotifyInput{
		ActorID: actorID, Type: "petition_published", EntityType: petitionEntity, EntityID: id,
		Title: "Your petition is now public", TitleTa: "உங்கள் மனு இப்போது பொதுவில் உள்ளது",
		Body:   "“" + p.title + "” was checked and is now on NammaTN Makkal Arangam, open for signatures.",
		BodyTa: "“" + p.title + "” சரிபார்க்கப்பட்டு, இப்போது நம்ம TN மக்கள் அரங்கத்தில் உள்ளது; கையெழுத்திடலாம்.",
	})
}

// notifyRestored tells the author that a hidden or merged petition is public
// again. Signers moved by a merge are not told; their signature simply returns.
func (s *ParticipationStore) notifyRestored(ctx context.Context, id int, actorID string) {
	if s.notifier == nil {
		return
	}
	ctx = context.WithoutCancel(ctx)
	p, err := s.petitionNotice(ctx, id)
	if err != nil {
		log.Printf("petitions: restored notice %d: %v", id, err)
		return
	}
	if p.authorID == "" {
		return
	}
	s.notifier.EnqueueMany([]string{p.authorID}, NotifyInput{
		ActorID: actorID, Type: "petition_restored", EntityType: petitionEntity, EntityID: id,
		Title: "Your petition is public again", TitleTa: "உங்கள் மனு மீண்டும் பொதுவில் காட்டப்படுகிறது",
		Body:   "“" + p.title + "” is back on NammaTN Makkal Arangam and open for signatures.",
		BodyTa: "“" + p.title + "” மீண்டும் நம்ம TN மக்கள் அரங்கத்தில் உள்ளது; கையெழுத்திடலாம்.",
	})
}

// notifyMerged tells the source's author and the signers whose signatures
// moved. The notice is about the source, so two merges stay two notices; its
// page leads to the target.
func (s *ParticipationStore) notifyMerged(ctx context.Context, sourceID, intoID int, moved []string, actorID string) {
	if s.notifier == nil {
		return
	}
	ctx = context.WithoutCancel(ctx)
	source, err := s.petitionNotice(ctx, sourceID)
	if err != nil {
		log.Printf("petitions: merge notice %d: %v", sourceID, err)
		return
	}
	target, err := s.petitionNotice(ctx, intoID)
	if err != nil {
		log.Printf("petitions: merge notice %d: %v", sourceID, err)
		return
	}
	s.notifier.EnqueueMany(append(moved, source.authorID), NotifyInput{
		ActorID: actorID, Type: "petition_merged", EntityType: petitionEntity, EntityID: sourceID,
		Title: "Petitions combined", TitleTa: "மனுக்கள் இணைக்கப்பட்டன",
		Body:   "“" + source.title + "” was combined with “" + target.title + "”. Its signatures were moved there.",
		BodyTa: "“" + source.title + "” என்ற மனு “" + target.title + "” என்ற மனுவுடன் இணைக்கப்பட்டது. அதன் கையெழுத்துகள் அங்கு மாற்றப்பட்டன.",
	})
}
