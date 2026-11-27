package repo

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/localpulse/service/internal/model"
)

// Community holds what readers add to a piece of content: comments and
// reactions. The same table pair serves articles and marketplace offers.
type Community struct {
	pool *pgxpool.Pool
}

func NewCommunity(pool *pgxpool.Pool) *Community {
	return &Community{pool: pool}
}

const (
	commentLimit  = 50
	commentMaxLen = 2000
)

// ForPost returns the comments and the reaction tally of one article. The
// viewer's own reaction is filled when userID is set.
func (c *Community) ForPost(ctx context.Context, postID, userID string) (model.ContentCommunity, error) {
	comments, err := c.postComments(ctx, postID)
	if err != nil {
		return model.ContentCommunity{}, err
	}
	reactions, err := c.postReactions(ctx, postID, userID)
	if err != nil {
		return model.ContentCommunity{}, err
	}
	return model.ContentCommunity{Reactions: reactions, Comments: comments, Count: len(comments)}, nil
}

func (c *Community) ForAd(ctx context.Context, adID, userID string) (model.ContentCommunity, error) {
	comments, err := c.adComments(ctx, adID)
	if err != nil {
		return model.ContentCommunity{}, err
	}
	reactions, err := c.adReactions(ctx, adID, userID)
	if err != nil {
		return model.ContentCommunity{}, err
	}
	return model.ContentCommunity{Reactions: reactions, Comments: comments, Count: len(comments)}, nil
}

func (c *Community) CommentPost(ctx context.Context, postID, userID, content string) (model.ContentComment, error) {
	var id string
	var createdAt time.Time
	err := c.pool.QueryRow(ctx, `
		INSERT INTO "PostComment" (id, "postId", "userId", content)
		SELECT gen_random_uuid(), p.id, $2, $3 FROM "Post" p WHERE p.id = $1 OR p.slug = $1
		RETURNING id, "createdAt"`, postID, userID, TrimText(content, commentMaxLen)).Scan(&id, &createdAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.ContentComment{}, ErrNotFound
	}
	if err != nil {
		return model.ContentComment{}, err
	}

	user, err := c.user(ctx, userID)
	if err != nil {
		return model.ContentComment{}, err
	}
	return model.ContentComment{ID: id, Content: TrimText(content, commentMaxLen),
		CreatedAt: createdAt.UTC().Format(time.RFC3339), User: user}, nil
}

func (c *Community) ReactPost(ctx context.Context, postID, userID, reaction string) error {
	_, err := c.pool.Exec(ctx, `
		INSERT INTO "PostReaction" (id, "postId", "userId", type)
		SELECT gen_random_uuid(), p.id, $2, $3 FROM "Post" p WHERE p.id = $1 OR p.slug = $1
		ON CONFLICT ("postId", "userId") DO UPDATE SET type = EXCLUDED.type`, postID, userID, reaction)
	return err
}

func (c *Community) postComments(ctx context.Context, postID string) ([]model.ContentComment, error) {
	rows, err := c.pool.Query(ctx, `
		SELECT cm.id, cm.content, cm."createdAt", u.id, u.name, u.email, u.role::text, u."createdAt"
		FROM "PostComment" cm
		JOIN "Post" p ON p.id = cm."postId"
		JOIN "User" u ON u.id = cm."userId"
		WHERE p.id = $1 OR p.slug = $1
		ORDER BY cm."createdAt" DESC LIMIT $2`, postID, commentLimit)
	if err != nil {
		return nil, err
	}
	return scanComments(rows, commentLimit)
}

func (c *Community) adComments(ctx context.Context, adID string) ([]model.ContentComment, error) {
	rows, err := c.pool.Query(ctx, `
		SELECT cm.id, cm.content, cm."createdAt", u.id, u.name, u.email, u.role::text, u."createdAt"
		FROM "MarketplaceAdComment" cm JOIN "User" u ON u.id = cm."userId"
		WHERE cm."adId" = $1 ORDER BY cm."createdAt" DESC LIMIT $2`, adID, commentLimit)
	if err != nil {
		return nil, err
	}
	return scanComments(rows, commentLimit)
}

func (c *Community) postReactions(ctx context.Context, postID, userID string) (model.ContentReactionSummary, error) {
	rows, err := c.pool.Query(ctx, `
		SELECT r.type, count(*), COALESCE(max(CASE WHEN r."userId" = $2 THEN r.type END), '')
		FROM "PostReaction" r JOIN "Post" p ON p.id = r."postId"
		WHERE p.id = $1 OR p.slug = $1
		GROUP BY r.type`, postID, userID)
	if err != nil {
		return model.ContentReactionSummary{}, err
	}
	return scanReactions(rows)
}

func (c *Community) adReactions(ctx context.Context, adID, userID string) (model.ContentReactionSummary, error) {
	rows, err := c.pool.Query(ctx, `
		SELECT r.type, count(*), COALESCE(max(CASE WHEN r."userId" = $2 THEN r.type END), '')
		FROM "MarketplaceAdReaction" r WHERE r."adId" = $1
		GROUP BY r.type`, adID, userID)
	if err != nil {
		return model.ContentReactionSummary{}, err
	}
	return scanReactions(rows)
}

func scanReactions(rows pgx.Rows) (model.ContentReactionSummary, error) {
	defer rows.Close()

	summary := model.ContentReactionSummary{Enabled: true}
	for rows.Next() {
		var kind, mine string
		var count int
		if err := rows.Scan(&kind, &count, &mine); err != nil {
			return model.ContentReactionSummary{}, err
		}
		summary.Total += count
		if mine != "" {
			summary.Mine = mine
		}
		switch kind {
		case model.ReactionLike:
			summary.Like = count
		case model.ReactionLove:
			summary.Love = count
		case model.ReactionSad:
			summary.Sad = count
		case model.ReactionAngry:
			summary.Angry = count
		}
	}
	return summary, rows.Err()
}

func scanComments(rows pgx.Rows, capacity int) ([]model.ContentComment, error) {
	defer rows.Close()

	comments := make([]model.ContentComment, 0, capacity)
	for rows.Next() {
		var comment model.ContentComment
		var createdAt, userCreated time.Time
		var userID, userName, userEmail, userRole string
		if err := rows.Scan(&comment.ID, &comment.Content, &createdAt,
			&userID, &userName, &userEmail, &userRole, &userCreated); err != nil {
			return nil, err
		}
		comment.CreatedAt = createdAt.UTC().Format(time.RFC3339)
		comment.User = &model.MarketplaceUser{
			ID: userID, Name: userName, Email: userEmail, Role: userRole,
			CreatedAt: userCreated.UTC().Format(time.RFC3339),
		}
		comments = append(comments, comment)
	}
	return comments, rows.Err()
}

func (c *Community) user(ctx context.Context, id string) (*model.MarketplaceUser, error) {
	var name, email, role string
	var createdAt time.Time
	if err := c.pool.QueryRow(ctx, `
		SELECT name, email, role::text, "createdAt" FROM "User" WHERE id = $1`, id).
		Scan(&name, &email, &role, &createdAt); err != nil {
		return nil, err
	}
	return &model.MarketplaceUser{
		ID: id, Name: name, Email: email, Role: role,
		CreatedAt: createdAt.UTC().Format(time.RFC3339),
	}, nil
}
