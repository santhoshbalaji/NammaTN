package store

// Which citizen reports are offered to search engines. The page's head and
// body fragments, the sitemap and the API's "indexable" field all use this one
// rule, so they cannot disagree.

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgxpool"
)

// A description this long says something about the place on its own.
const issueMinDescription = 40

// The other two signals, as the issue page shows them (alias i = issues).
const (
	issueHasPhotoSQL = `(COALESCE(i.photo_url,'') <> '' OR COALESCE(i.fixed_photo_url,'') <> '')`
	// The Updates thread, and the official replies recorded from X.
	issueHasReplySQL = `(EXISTS (SELECT 1 FROM issue_updates u WHERE u.issue_id = i.id)
		OR EXISTS (SELECT 1 FROM issue_x_responses x WHERE x.issue_id = i.id AND x.removed_at IS NULL))`
)

// IssueIndexable reports whether a public report says enough to be worth
// indexing. A report is thin only when its description is under 40 characters
// AND it has no photo AND nobody has posted a public update or reply; thin
// reports stay public, they are only marked noindex.
func IssueIndexable(description string, hasPhoto, hasReply bool) bool {
	return hasPhoto || hasReply || utf8.RuneCountInString(strings.TrimSpace(description)) >= issueMinDescription
}

// SitemapIssue is one indexable public report and when it last changed.
type SitemapIssue struct {
	ID        int
	UpdatedAt time.Time
}

// IndexableIssues lists the public reports offered to search engines, newest
// first, from the newest 5000.
func IndexableIssues(ctx context.Context, pool *pgxpool.Pool) ([]SitemapIssue, error) {
	rows, err := pool.Query(ctx, `
		SELECT i.id, i.updated_at, COALESCE(i.description,''), `+issueHasPhotoSQL+`, `+issueHasReplySQL+`
		FROM issues i WHERE i.is_public ORDER BY i.id DESC LIMIT 5000`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []SitemapIssue
	for rows.Next() {
		var (
			i               SitemapIssue
			description     string
			photo, hasReply bool
		)
		if err := rows.Scan(&i.ID, &i.UpdatedAt, &description, &photo, &hasReply); err != nil {
			return nil, err
		}
		if IssueIndexable(description, photo, hasReply) {
			out = append(out, i)
		}
	}
	return out, rows.Err()
}
