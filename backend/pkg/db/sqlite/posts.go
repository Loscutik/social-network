package sqlite

import (
	"database/sql"
	"errors"
	"fmt"
	"reflect"
	"strings"

	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/helpers"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/models"
)

const (
	SelectPostByIDQuery = `SELECT p.id, p.theme, p.content, p.images, p.category, p.userID, u.userName, u.dateCreate, p.dateCreate, p.commentsQuantity, 
count(CASE WHEN pl.like THEN TRUE END), count(CASE WHEN NOT pl.like THEN TRUE END), 
(CASE WHEN p.id IN (SELECT messageID FROM posts_likes pl  WHERE pl.userID = ? AND pl.like=true)  THEN 1
	 WHEN p.id IN (SELECT messageID FROM posts_likes pl  WHERE pl.userID = ? AND pl.like=false) THEN 0
	 ELSE -1 END)
FROM posts p
LEFT JOIN users u ON u.id=p.userID
LEFT JOIN posts_likes pl ON pl.messageID=p.id 
WHERE p.id = ?;
`

	SelectPostsByConditionQuery = `SELECT p.id, p.theme, p.content, p.images, p.category, p.userID, u.userName, u.dateCreate, p.dateCreate, p.commentsQuantity,  
count(CASE WHEN pl.like THEN TRUE END), count(CASE WHEN NOT pl.like THEN TRUE END),
(CASE WHEN ul.like is NULL THEN -1 WHEN ul.like THEN 1 WHEN NOT  ul.like THEN 0 END)
		
FROM posts p
LEFT JOIN users u ON u.id=p.userID
LEFT JOIN posts_likes pl ON pl.messageID=p.id 
LEFT JOIN (SELECT messageID, like FROM posts_likes pl  WHERE pl.userID = ?) ul ON ul.messageID=p.id 
`
)

/*
inserts a new post into DB, returns an ID for the post
*/
func (f *DBModel) AddPost(post *models.Post) (*models.Post, error) {
	joinedCats := strings.Join(post.Categories, ";")

	var strOfImages sql.NullString
	if len(post.Content.Images) != 0 {
		strOfImages.String = strings.Join(post.Content.Images, ",")
		strOfImages.Valid = true
	}

	postID, err := helpers.GenerateNewUUID()
	if err != nil {
		return nil, err
	}
	// TODO may be get date from frontend - it could be more precise
	dateCreate := helpers.GetCurrentTime()

	q := `INSERT INTO posts (id, theme, content, images, category, userID, dateCreate, commentsQuantity) VALUES (?,?,?,?,?,?,?,?)`
	_, err = f.DB.Exec(q, postID, post.Theme, post.Content.Text, strOfImages, joinedCats, post.Content.Author.ID, dateCreate, 0)
	if err != nil {
		return nil, err
	}

	post.Content.DateCreate = dateCreate
	post.ID = postID
	post.Comments = nil
	post.CommentsQuantity = 0

	return post, nil
}

/*
search in the DB a post by the given ID
*/
func (f *DBModel) GetPostByID(id string, userIDForReaction string) (*models.Post, error) {
	// use Query instead of QueryRow to get using scanRowToPost function
	rows, err := f.DB.Query(SelectPostByIDQuery, userIDForReaction, userIDForReaction, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var post *models.Post
	if rows.Next() {
		post, err = scanRowToPost(rows)
		if err != nil {
			return nil, err
		}
	}else{
		return nil, models.ErrNoRecord
	}

	if post.CommentsQuantity > 0 {
		post.Comments, err = f.GetCommentsByPostID(id, userIDForReaction, 10, 0)
		if err != nil {
			return nil, err
		}
	}

	return post, nil
}

func assemblePost(post *models.Post, postID, theme, content, images, category, userID, userName sql.NullString,
	commentsQuantity sql.NullInt64, userCreate, postCreate sql.NullTime,
) *models.Post {
	post.ID = postID.String
	post.Theme = theme.String
	post.Content.Text = content.String
	post.Content.Images = getImagesArray(images)
	post.Categories = strings.Split(category.String, ";")
	post.Content.Author.ID = userID.String
	post.Content.Author.Username = userName.String
	post.CommentsQuantity = int(commentsQuantity.Int64)
	post.Content.Author.DateCreate = userCreate.Time
	post.Content.DateCreate = postCreate.Time

	return post
}

/*
convert string containing a list of images file names to an array
*/
func getImagesArray(imagesStr sql.NullString) []string {
	if imagesStr.Valid {
		imagesNames := strings.Split(imagesStr.String, ",")
		for i := 0; i < len(imagesNames)-1; i++ {
			if imagesNames[i] == "" {
				imagesNames = append(imagesNames[:i], imagesNames[i+1])
			}
		}
		if imagesNames[len(imagesNames)-1] == "" {
			imagesNames = imagesNames[:len(imagesNames)-1]
		}
		return imagesNames
	}
	return nil
}

/*
returns 'postNumbers' posts with ids less than 'beforeId' and matching the filter.
The posts are sorted by date of creation in descending order.
The parametr userID is used to mark the user's reaction to a post.
If beforeId and/or postNumbers is less or equal to 0 it will ignore the conditions.
*/
func (f *DBModel) GetPosts(filter models.Filter, userIDForReaction string, limit, offset int) ([]*models.Post, error) {
	condition := ""
	var arguments []any
	v := reflect.ValueOf(filter)
	for _, field := range reflect.VisibleFields(reflect.TypeOf(filter)) {
		// if either of the fields !=0 add conditions to the query
		if !v.FieldByIndex(field.Index).IsZero() {
			condition = ` WHERE `
			arguments = []any{}
			if filter.AuthorID != "" {
				condition += ` p.userID= ? AND `
				arguments = append(arguments, filter.AuthorID)
			}

			if filter.LikedByUserID != "" {
				condition += ` p.id IN (SELECT messageID FROM posts_likes pl  WHERE pl.userID = ? AND pl.like=true) AND `
				arguments = append(arguments, filter.LikedByUserID)
			}

			if filter.DisLikedByUserID != "" {
				condition += ` p.id IN (SELECT messageID FROM posts_likes pl  WHERE pl.userID = ? AND pl.like=false) AND `
				arguments = append(arguments, filter.DisLikedByUserID)
			}

			condition = strings.TrimSuffix(condition, `AND `)
			break
		}
	}

	return f.getPostsByCondition(condition, arguments, userIDForReaction, limit, offset)
}

/*
returns posts that have got the given category
*/
func (f *DBModel) GetPostsLikedByUser(userID string, limit, offset int) ([]*models.Post, error) {
	condition := ` WHERE p.id IN (SELECT messageID FROM posts_likes pl  WHERE pl.userID = ? AND pl.like=true) `
	arguments := []any{userID}

	return f.getPostsByCondition(condition, arguments, userID, limit, offset)
}

/*
addes the condition to a query and run it. Returnes found posts
*/
func (f *DBModel) getPostsByCondition(condition string, argumentsForCondition []any, userID string, limit, offset int) ([]*models.Post, error) {
	query := SelectPostsByConditionQuery + condition +
		` GROUP BY p.id 
		ORDER BY p.dateCreate DESC, p.id
		LIMIT ? OFFSET ?
		`
	// exequting the query
	var rows *sql.Rows
	var err error
	arguments := append([]any{userID}, argumentsForCondition...)
	arguments = append(arguments, limit, offset)
	rows, err = f.DB.Query(query, arguments...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// parsing the query's result
	var posts []*models.Post
	authors := make(map[string]*models.User)

	// add the first post without condition
	for rows.Next() {
		post, err := scanRowToPost(rows)
		if err != nil {
			return nil, err
		}
		addNewPostStruct(&posts, post, authors)
	}

	if err := rows.Err(); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, models.ErrNoRecord
		}
		return nil, err
	}

	return posts, nil
}

/*
scans and prefilles an item of modelPost for getPosts and getPostById
*/
func scanRowToPost(rows *sql.Rows) (*models.Post, error) {
	post := &models.Post{}
	post.Content.Likes = make([]int, models.N_REACTIONS)
	post.Content.Author = &models.User{}

	var postID, theme, content, images, category, userID, userName sql.NullString
	var commentsQuantity sql.NullInt64
	var userCreate, postCreate sql.NullTime

	// parse the row with fields:
	// p.id, p.theme, p.content, p.images, p.category, p.userID, u.userName, u.dateCreate, p.dateCreate, p.commentsQuantity,
	// count(CASE WHEN pl.like THEN TRUE END), count(CASE WHEN NOT pl.like THEN TRUE END),
	// (CASE WHEN ul.like is NULL THEN -1 WHEN ul.like THEN 1 WHEN NOT  ul.like THEN 0 END)
	err := rows.Scan(&postID, &theme, &content, &images, &category,
		&userID, &userName, &userCreate,
		&postCreate, &commentsQuantity,
		&post.Content.Likes[models.LIKE], &post.Content.Likes[models.DISLIKE],
		&post.Content.UserReaction,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, models.ErrNoRecord
		}
		return nil, err
	}

	if !postID.Valid {
		return nil, models.ErrNoRecord
	}

	post = assemblePost(post, postID, theme, content, images, category, userID, userName, commentsQuantity, userCreate, postCreate)

	return post, err
}

/*
creates an item of modelPost type and addes it to the slice. Used in the getPostsByCondition function
*/
func addNewPostStruct(posts *[]*models.Post, post *models.Post, authors map[string]*models.User) {
	// find out if the author in the current row is found before, if yes, keep that previouse one
	if existingAuthor, ok := authors[post.Content.Author.ID]; ok {
		post.Content.Author = existingAuthor
	} else {
		authors[post.Content.Author.ID] = post.Content.Author
	}
	*posts = append(*posts, post)
}

/*
modify a post with the given id
*/
func (f *DBModel) ModifyPost(id string, theme, content string, images []string) error {
	fields := ""
	fieldsValues := []any{}
	if theme != "" {
		fields += "theme=?, "
		fieldsValues = append(fieldsValues, theme)
	}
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

	q := fmt.Sprintf("UPDATE posts SET %s WHERE id=?", fields)
	_, err := f.DB.Exec(q, fieldsValues...)
	if err != nil {
		return err
	}

	return nil
}

/*
increace the post's commentsQuantity
*/
func (f *DBModel) increaseCommentsQuantityForPost(id string) error {
	_, err := f.DB.Exec(`UPDATE posts SET commentsQuantity=commentsQuantity+1 WHERE id=?`, id)
	if err != nil {
		return err
	}

	return nil
}

/*
decreace the post's commentsQuantity
*/
func (f *DBModel) decreaseCommentsQuantityForPost(id string) error {
	_, err := f.DB.Exec(`UPDATE posts SET commentsQuantity=commentsQuantity-1 WHERE id=?`, id)
	if err != nil {
		return err
	}

	return nil
}

/*
Delete a comment from the database (this is "hard" delete, we should use "soft" delete instead)
*/
func (f *DBModel) DeletePost(id string) error {
	res, err := f.DB.Exec("DELETE FROM posts WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("post delete failed: %w", err)
	}

	rowsNumber, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("post delete failed: %w", err)
	}
	if rowsNumber != 1 {
		return fmt.Errorf("post delete failed: deleted %d rows, expected 1", rowsNumber)
	}

	return nil
}
