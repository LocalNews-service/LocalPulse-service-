package marketplacerepo

import (
	"context"
	"time"

	"github.com/localpulse/service/internal/model"
)

// ToggleFavorite dodaje lub usuwa ogłoszenie z obserwowanych.
func (r *Repo) ToggleFavorite(ctx context.Context, userID, adID string) (bool, error) {
	tag, err := r.pool.Exec(ctx, `DELETE FROM "MarketplaceFavorite" WHERE "userId" = $1 AND "adId" = $2`, userID, adID)
	if err != nil {
		return false, err
	}
	if tag.RowsAffected() > 0 {
		return false, nil
	}
	if _, err := r.pool.Exec(ctx, `
		INSERT INTO "MarketplaceFavorite" (id, "userId", "adId") VALUES (gen_random_uuid(), $1, $2)`, userID, adID); err != nil {
		return false, err
	}
	return true, nil
}

// Favorites zwraca obserwowane ogłoszenia użytkownika.
func (r *Repo) Favorites(ctx context.Context, userID string) ([]model.MarketplaceAd, error) {
	return r.scanAds(ctx, adSelect+`
		WHERE a.id IN (SELECT "adId" FROM "MarketplaceFavorite" WHERE "userId" = $1)
		ORDER BY a."createdAt" DESC`, userID)
}

// SendMessage zapisuje wiadomość.
func (r *Repo) SendMessage(ctx context.Context, senderID, receiverID string, adID *string, message string, imageURL *string) (model.MarketplaceMessage, error) {
	var id string
	var createdAt time.Time
	err := r.pool.QueryRow(ctx, `
		INSERT INTO "MarketplaceMessage" (id, "senderId", "receiverId", "adId", message, "imageUrl")
		VALUES (gen_random_uuid(), $1, $2, $3, $4, $5) RETURNING id, "createdAt"`,
		senderID, receiverID, adID, message, imageURL).Scan(&id, &createdAt)
	if err != nil {
		return model.MarketplaceMessage{}, err
	}
	sender, err := r.user(ctx, senderID)
	if err != nil {
		return model.MarketplaceMessage{}, err
	}
	receiver, err := r.user(ctx, receiverID)
	if err != nil {
		return model.MarketplaceMessage{}, err
	}
	return model.MarketplaceMessage{
		ID: id, Message: message, ImageURL: imageURL, CreatedAt: createdAt.UTC().Format(time.RFC3339),
		Sender: sender, Receiver: receiver, AdID: adID,
	}, nil
}

// MessagesWith zwraca rozmowę z użytkownikiem i oznacza ją jako przeczytaną.
func (r *Repo) MessagesWith(ctx context.Context, userID, otherID string) ([]model.MarketplaceMessage, error) {
	if _, err := r.pool.Exec(ctx, `
		UPDATE "MarketplaceMessage" SET "isRead" = true
		WHERE "senderId" = $1 AND "receiverId" = $2 AND "isRead" = false`, otherID, userID); err != nil {
		return nil, err
	}

	rows, err := r.pool.Query(ctx, `
		SELECT m.id, m.message, m."imageUrl", m."isRead", m."createdAt", m."adId",
			s.id, s.name, s.email, s.role::text, s."createdAt",
			rc.id, rc.name, rc.email, rc.role::text, rc."createdAt"
		FROM "MarketplaceMessage" m
		JOIN "User" s ON s.id = m."senderId"
		JOIN "User" rc ON rc.id = m."receiverId"
		WHERE (m."senderId" = $1 AND m."receiverId" = $2) OR (m."senderId" = $2 AND m."receiverId" = $1)
		ORDER BY m."createdAt" ASC`, userID, otherID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	messages := make([]model.MarketplaceMessage, 0, 16)
	for rows.Next() {
		var message model.MarketplaceMessage
		var createdAt, senderCreated, receiverCreated time.Time
		var senderID, senderName, senderEmail, senderRole string
		var receiverID, receiverName, receiverEmail, receiverRole string
		if err := rows.Scan(&message.ID, &message.Message, &message.ImageURL, &message.IsRead, &createdAt, &message.AdID,
			&senderID, &senderName, &senderEmail, &senderRole, &senderCreated,
			&receiverID, &receiverName, &receiverEmail, &receiverRole, &receiverCreated); err != nil {
			return nil, err
		}
		message.CreatedAt = createdAt.UTC().Format(time.RFC3339)
		message.Sender = buildUser(senderID, senderName, senderEmail, senderRole, senderCreated)
		message.Receiver = buildUser(receiverID, receiverName, receiverEmail, receiverRole, receiverCreated)
		messages = append(messages, message)
	}
	return messages, rows.Err()
}

// Conversations zwraca skróty rozmów użytkownika.
func (r *Repo) Conversations(ctx context.Context, userID string) ([]model.MarketplaceConversation, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT DISTINCT ON (other.id) other.id, other.name, other.email, other.role::text, other."createdAt",
			m.message, m."createdAt", m."adId"
		FROM "MarketplaceMessage" m
		JOIN "User" other ON other.id = CASE WHEN m."senderId" = $1 THEN m."receiverId" ELSE m."senderId" END
		WHERE m."senderId" = $1 OR m."receiverId" = $1
		ORDER BY other.id, m."createdAt" DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	conversations := make([]model.MarketplaceConversation, 0, 16)
	for rows.Next() {
		var conversation model.MarketplaceConversation
		var otherID, otherName, otherEmail, otherRole string
		var otherCreated, createdAt time.Time
		var adID *string
		if err := rows.Scan(&otherID, &otherName, &otherEmail, &otherRole, &otherCreated,
			&conversation.LastMessage, &createdAt, &adID); err != nil {
			return nil, err
		}
		conversation.User = buildUser(otherID, otherName, otherEmail, otherRole, otherCreated)
		conversation.CreatedAt = createdAt.UTC().Format(time.RFC3339)
		if adID != nil {
			if ad, err := r.ByID(ctx, *adID); err == nil {
				conversation.Ad = &ad
			}
		}
		conversations = append(conversations, conversation)
	}
	return conversations, rows.Err()
}

// SellerReviews zwraca opinie o sprzedawcy.
func (r *Repo) SellerReviews(ctx context.Context, sellerID string) (model.MarketplaceSellerReviews, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT rv.id, rv.rating, rv.comment, rv."createdAt",
			u.id, u.name, u.email, u.role::text, u."createdAt"
		FROM "MarketplaceReview" rv JOIN "User" u ON u.id = rv."reviewerId"
		WHERE rv."sellerId" = $1 ORDER BY rv."createdAt" DESC`, sellerID)
	if err != nil {
		return model.MarketplaceSellerReviews{}, err
	}
	defer rows.Close()

	reviews := make([]model.MarketplaceReview, 0, 16)
	total := 0
	for rows.Next() {
		var review model.MarketplaceReview
		var createdAt, reviewerCreated time.Time
		var reviewerID, reviewerName, reviewerEmail, reviewerRole string
		if err := rows.Scan(&review.ID, &review.Rating, &review.Comment, &createdAt,
			&reviewerID, &reviewerName, &reviewerEmail, &reviewerRole, &reviewerCreated); err != nil {
			return model.MarketplaceSellerReviews{}, err
		}
		review.CreatedAt = createdAt.UTC().Format(time.RFC3339)
		review.Reviewer = buildUser(reviewerID, reviewerName, reviewerEmail, reviewerRole, reviewerCreated)
		reviews = append(reviews, review)
		total += review.Rating
	}
	if err := rows.Err(); err != nil {
		return model.MarketplaceSellerReviews{}, err
	}

	average := 0.0
	if len(reviews) > 0 {
		average = float64(total) / float64(len(reviews))
		average = float64(int(average*100+0.5)) / 100
	}
	return model.MarketplaceSellerReviews{Average: average, Data: reviews}, nil
}

// CreateReview dodaje opinię o sprzedawcy.
func (r *Repo) CreateReview(ctx context.Context, reviewerID, sellerID string, rating int, comment *string) (model.MarketplaceReview, error) {
	var id string
	var createdAt time.Time
	err := r.pool.QueryRow(ctx, `
		INSERT INTO "MarketplaceReview" (id, "reviewerId", "sellerId", rating, comment)
		VALUES (gen_random_uuid(), $1, $2, $3, $4) RETURNING id, "createdAt"`,
		reviewerID, sellerID, rating, comment).Scan(&id, &createdAt)
	if err != nil {
		return model.MarketplaceReview{}, err
	}
	reviewer, err := r.user(ctx, reviewerID)
	if err != nil {
		return model.MarketplaceReview{}, err
	}
	return model.MarketplaceReview{
		ID: id, Rating: rating, Comment: comment,
		CreatedAt: createdAt.UTC().Format(time.RFC3339), Reviewer: reviewer,
	}, nil
}

// CreateReport zapisuje zgłoszenie naruszenia.
func (r *Repo) CreateReport(ctx context.Context, userID, adID, reason string, note *string) (string, string, error) {
	var id, status string
	err := r.pool.QueryRow(ctx, `
		INSERT INTO "MarketplaceReport" (id, "userId", "adId", reason, note)
		VALUES (gen_random_uuid(), $1, $2, $3::"MarketplaceReportReason", $4)
		RETURNING id, status::text`, userID, adID, reason, note).Scan(&id, &status)
	return id, status, err
}

// Reports zwraca zgłoszenia naruszeń dla redakcji.
func (r *Repo) Reports(ctx context.Context) ([]model.MarketplaceReport, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT rp.id, rp.reason::text, rp.status::text, rp.note, rp."createdAt",
			u.id, u.name, u.email, u.role::text, u."createdAt", rp."adId"
		FROM "MarketplaceReport" rp
		JOIN "User" u ON u.id = rp."userId"
		ORDER BY rp."createdAt" DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	reports := make([]model.MarketplaceReport, 0, 16)
	for rows.Next() {
		var report model.MarketplaceReport
		var createdAt, userCreated time.Time
		var userID, userName, userEmail, userRole string
		var adID string
		if err := rows.Scan(&report.ID, &report.Reason, &report.Status, &report.Note, &createdAt,
			&userID, &userName, &userEmail, &userRole, &userCreated, &adID); err != nil {
			return nil, err
		}
		report.CreatedAt = createdAt.UTC().Format(time.RFC3339)
		report.User = buildUser(userID, userName, userEmail, userRole, userCreated)
		if ad, err := r.ByID(ctx, adID); err == nil {
			report.Ad = &ad
		}
		reports = append(reports, report)
	}
	return reports, rows.Err()
}

// UpdateReport zmienia status zgłoszenia i opcjonalnie ukrywa ogłoszenie.
func (r *Repo) UpdateReport(ctx context.Context, id, status string, hideAd bool) (string, error) {
	var adID *string
	err := r.pool.QueryRow(ctx, `
		UPDATE "MarketplaceReport" SET status = $2::"MarketplaceReportStatus"
		WHERE id = $1 RETURNING "adId"`, id, status).Scan(&adID)
	if err != nil {
		return "", err
	}
	if hideAd && adID != nil {
		if _, err := r.pool.Exec(ctx, `UPDATE "MarketplaceAd" SET status = 'HIDDEN', "updatedAt" = now() WHERE id = $1`, *adID); err != nil {
			return "", err
		}
	}
	return status, nil
}

// React zapisuje reakcję na ogłoszenie.
func (r *Repo) React(ctx context.Context, userID, adID, reactionType string) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO "MarketplaceAdReaction" (id, "userId", "adId", type)
		VALUES (gen_random_uuid(), $1, $2, $3)
		ON CONFLICT ("userId", "adId") DO UPDATE SET type = EXCLUDED.type`, userID, adID, reactionType)
	return err
}

// Comment dodaje komentarz do ogłoszenia.
func (r *Repo) Comment(ctx context.Context, userID, adID, content string) (model.MarketplaceComment, error) {
	var id string
	var createdAt time.Time
	err := r.pool.QueryRow(ctx, `
		INSERT INTO "MarketplaceAdComment" (id, "userId", "adId", content)
		VALUES (gen_random_uuid(), $1, $2, $3) RETURNING id, "createdAt"`, userID, adID, content).Scan(&id, &createdAt)
	if err != nil {
		return model.MarketplaceComment{}, err
	}
	user, err := r.user(ctx, userID)
	if err != nil {
		return model.MarketplaceComment{}, err
	}
	return model.MarketplaceComment{ID: id, Content: content, CreatedAt: createdAt.UTC().Format(time.RFC3339), User: user}, nil
}

// Comments zwraca komentarze ogłoszenia.
func (r *Repo) Comments(ctx context.Context, adID string, limit int) ([]model.MarketplaceComment, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT cm.id, cm.content, cm."createdAt", u.id, u.name, u.email, u.role::text, u."createdAt"
		FROM "MarketplaceAdComment" cm JOIN "User" u ON u.id = cm."userId"
		WHERE cm."adId" = $1 ORDER BY cm."createdAt" DESC LIMIT $2`, adID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	comments := make([]model.MarketplaceComment, 0, limit)
	for rows.Next() {
		var comment model.MarketplaceComment
		var createdAt, userCreated time.Time
		var userID, userName, userEmail, userRole string
		if err := rows.Scan(&comment.ID, &comment.Content, &createdAt,
			&userID, &userName, &userEmail, &userRole, &userCreated); err != nil {
			return nil, err
		}
		comment.CreatedAt = createdAt.UTC().Format(time.RFC3339)
		comment.User = buildUser(userID, userName, userEmail, userRole, userCreated)
		comments = append(comments, comment)
	}
	return comments, rows.Err()
}

// Follow zapisuje obserwację użytkownika.
func (r *Repo) Follow(ctx context.Context, followerID, followingID string) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO "MarketplaceUserFollow" (id, "followerId", "followingId")
		VALUES (gen_random_uuid(), $1, $2)
		ON CONFLICT ("followerId", "followingId") DO NOTHING`, followerID, followingID)
	return err
}

// Unfollow usuwa obserwację.
func (r *Repo) Unfollow(ctx context.Context, followerID, followingID string) error {
	_, err := r.pool.Exec(ctx, `
		DELETE FROM "MarketplaceUserFollow" WHERE "followerId" = $1 AND "followingId" = $2`, followerID, followingID)
	return err
}

// Autocomplete zwraca podpowiedzi wyszukiwania.
func (r *Repo) Autocomplete(ctx context.Context, query string) ([]string, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT title, city, tags FROM "MarketplaceAd"
		WHERE status = 'ACTIVE' AND (title ILIKE '%' || $1 || '%' OR city ILIKE '%' || $1 || '%' OR $2 = ANY(tags))
		LIMIT 10`, query, "#"+query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	seen := make(map[string]struct{}, 20)
	suggestions := make([]string, 0, 10)
	add := func(value string) {
		if value == "" || len(suggestions) >= 10 {
			return
		}
		if _, ok := seen[value]; ok {
			return
		}
		seen[value] = struct{}{}
		suggestions = append(suggestions, value)
	}
	for rows.Next() {
		var title, city string
		var tags []string
		if err := rows.Scan(&title, &city, &tags); err != nil {
			return nil, err
		}
		add(title)
		add(city)
		for _, tag := range tags {
			add(tag)
		}
	}
	return suggestions, rows.Err()
}

func (r *Repo) user(ctx context.Context, id string) (*model.MarketplaceUser, error) {
	var name, email, role string
	var createdAt time.Time
	if err := r.pool.QueryRow(ctx, `SELECT name, email, role::text, "createdAt" FROM "User" WHERE id = $1`, id).
		Scan(&name, &email, &role, &createdAt); err != nil {
		return nil, err
	}
	return buildUser(id, name, email, role, createdAt), nil
}

func buildUser(id, name, email, role string, createdAt time.Time) *model.MarketplaceUser {
	clientRole := "user"
	if role == "EDITOR" {
		clientRole = "editor"
	}
	return &model.MarketplaceUser{
		ID: id, Name: name, Email: email, Role: clientRole,
		CreatedAt: createdAt.UTC().Format(time.RFC3339),
	}
}
