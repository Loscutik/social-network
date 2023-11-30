package sqlite

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/helpers"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/models"
)

const (
	SelectCommentsForPostIDQuery = `-- select comments.
		SELECT c.id, c.content, c.images, c.userID, u.userName, u.dateCreate, c.dateCreate, 
			count(CASE WHEN cl.like THEN TRUE END), count(CASE WHEN NOT cl.like THEN TRUE END), 
			(CASE WHEN c.id IN (SELECT messageID FROM comments_likes cl  WHERE cl.userID = ? AND cl.like=true)  THEN 1
				      WHEN c.id IN (SELECT messageID FROM comments_likes cl  WHERE cl.userID = ? AND cl.like=false) THEN 0
					  ELSE -1 END)
	    FROM comments c
		LEFT JOIN users u ON u.id=c.userID
	    LEFT JOIN comments_likes cl ON cl.messageID=c.id 
		WHERE c.postID = ?		 
		GROUP BY c.id
		ORDER BY c.dateCreate DESC
		LIMIT ? OFFSET ?;
`

	SelectCommentByIDQuery = `SELECT c.id, c.content, c.images, c.userID, u.userName, u.dateCreate, c.dateCreate, c.postID, 
			count(CASE WHEN cl.like THEN TRUE END), count(CASE WHEN NOT cl.like THEN TRUE END) 
	    FROM comments c
		LEFT JOIN users u ON u.id=c.userID
	    LEFT JOIN comments_likes cl ON cl.messageID=c.id 
		WHERE c.id = ?		 
		GROUP BY c.id;
		`
)

func (f *DBModel) GetCommentsByPostID(postID, userID string, limit, offset int) ([]*models.Comment, error) {
	rows, err := f.DB.Query(SelectCommentsForPostIDQuery, userID, userID, postID, limit, offset)
	if err != nil && err != sql.ErrNoRows {
		return nil, err
	}
	defer rows.Close()

	var comments []*models.Comment
	for rows.Next() {
		comment, err := scanRowForCommentsByPostID(rows)
		if err != nil {
			return nil, err
		}

		comments = append(comments, comment)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return comments, nil
}

/*
scan and prefilles an item of models.Comment for getCommentsByPostID
*/
func scanRowForCommentsByPostID(rows *sql.Rows) (*models.Comment, error) {
	comment := &models.Comment{}
	comment.Content.Author = &models.User{}
	comment.Content.Likes = make([]int, models.N_REACTIONS)
	var images sql.NullString

	// parse the row with fields:
	// c.id, c.content, c.images, c.userID, u.userName, u.dateCreate, c.dateCreate,
	// count(CASE WHEN cl.like THEN TRUE END), count(CASE WHEN NOT cl.like THEN TRUE END)
	// (CASE WHEN p.id IN (SELECT messageID FROM comments_likes cl  WHERE cl.userID = ? AND cl.like=true)  THEN 1
	// 		      WHEN p.id IN (SELECT messageID FROM comments_likes cl  WHERE cl.userID = ? AND cl.like=false) THEN 0
	// 			  ELSE -1 END)
	err := rows.Scan(&comment.ID,
		&comment.Content.Text, &images,
		&comment.Content.Author.ID, &comment.Content.Author.Username, &comment.Content.Author.DateCreate,
		&comment.Content.DateCreate,
		&comment.Content.Likes[models.LIKE], &comment.Content.Likes[models.DISLIKE],
		&comment.Content.UserReaction,
	)
	if err != nil {
		return nil, err
	}

	comment.Content.Images = getImagesArray(images)
	return comment, nil
}

/*
inserts a new comment into DB, returns an ID for the comment
*/
func (f *DBModel) AddComment(postID string, text string, images []string, authorID string) (*models.Comment, error) {
	var strOfImages sql.NullString

	if len(images) != 0 {
		strOfImages.String = strings.Join(images, ",")
		strOfImages.Valid = true
	}

	var err error
	commentID, err := helpers.GenerateNewUUID()
	if err != nil {
		return nil, err
	}

	// TODO may be get date from frontend - it could be more precise
	dateCreate := helpers.GetCurrentTime()

	q := `INSERT INTO comments (id, content, images, userID, dateCreate, postID) VALUES (?,?,?,?,?,?)`
	_, err = f.DB.Exec(q, commentID, text, strOfImages, authorID, dateCreate, postID)
	if err != nil {
		return nil, err
	}

	err = f.increaseCommentsQuantityForPost(postID)
	if err != nil {
		return nil, err
	}

	author := models.User{
		ID: authorID,
	}
	content := models.Content{
		Author:     &author,
		Text:       text,
		Images:     images,
		DateCreate: dateCreate,
	}
	comment := &models.Comment{
		ID:      commentID,
		Content: content,
		PostID:  postID,
	}
	return comment, nil
}

/*
modify a comment with the given id
*/
func (f *DBModel) ModifyComment(id string, content string, images []string) error {
	fields := ""
	fieldsValues := []any{}
	if content != "" {
		fields += "content=?, "
		fieldsValues = append(fieldsValues, content)
	}
	if len(images) != 0 {
		fields += "images=?, "
		fieldsValues = append(fieldsValues, strings.Join(images, ","))
	}
	fields, ok := strings.CutSuffix(fields, ", ")
	if !ok {
		panic("cant cut the , after fields list in func modufyPost")
	}
	fieldsValues = append(fieldsValues, id)

	q := fmt.Sprintf("UPDATE comments SET %s WHERE id=?", fields)
	_, err := f.DB.Exec(q, fieldsValues...)
	if err != nil {
		return err
	}

	return nil
}

/*
search in the DB a comment by the given ID returns comment and its postID
*/
func (f *DBModel) GetCommentByID(id string) (*models.Comment, error) {
	row := f.DB.QueryRow(SelectCommentByIDQuery, id)
	// get a comment
	comment := &models.Comment{}
	comment.Content.Author = &models.User{}
	comment.Content.Likes = make([]int, models.N_REACTIONS)
	var images sql.NullString
	// parse the row with fields:
	// c.id, c.content, c.images, c.userID, u.userName, u.dateCreate, c.dateCreate, c.postID,
	// count(CASE WHEN cl.like THEN TRUE END), count(CASE WHEN NOT cl.like THEN TRUE END)
	err := row.Scan(&comment.ID,
		&comment.Content.Text, &images,
		&comment.Content.Author.ID, &comment.Content.Author.Username, &comment.Content.Author.DateCreate,
		&comment.Content.DateCreate, &comment.PostID,
		&comment.Content.Likes[models.LIKE], &comment.Content.Likes[models.DISLIKE],
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, models.ErrNoRecord
		}
		return nil, err
	}

	comment.Content.Images = getImagesArray(images)

	return comment, nil
}

/*
Delete a comment from the database (this is "hard" delete, we should use "soft" delete instead)
*/
func (f *DBModel) DeleteComment(id string) error {
	row := f.DB.QueryRow(`SELECT c.postID FROM comments c WHERE c.id = ? `, id)
	var postID string
	err := row.Scan(&postID)
	if err != nil {
		return fmt.Errorf("cant get postID for comment to delete: %w", err)
	}

	_, err = f.DB.Exec("DELETE FROM comments WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("comment delete failed: %w", err)
	}

	err = f.decreaseCommentsQuantityForPost(postID)
	if err != nil {
		return err
	}

	return nil
}
