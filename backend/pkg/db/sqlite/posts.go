package sqlite

import (
	"database/sql"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"time"

	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/helpers"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/models"
)

const (
	SelectPostByIDQuery = `SELECT p.id, p.theme, p.content, p.images, p.categories, p.userID, u.userName, u.dateCreate, p.dateCreate, p.commentsQuantity, 
count(CASE WHEN pl.like THEN TRUE END), count(CASE WHEN NOT pl.like THEN TRUE END), 
(CASE WHEN p.id IN (SELECT messageID FROM posts_likes pl  WHERE pl.userID = ? AND pl.like=true)  THEN 1
	 WHEN p.id IN (SELECT messageID FROM posts_likes pl  WHERE pl.userID = ? AND pl.like=false) THEN 0
	 ELSE -1 END)
FROM posts p
LEFT JOIN users u ON u.id=p.userID
LEFT JOIN posts_likes pl ON pl.messageID=p.id 
WHERE p.id = ?;
`

	SelectPostsByConditionQuery = `SELECT p.id, p.theme, p.content, p.images, p.categories, p.userID, u.userName, u.dateCreate, p.dateCreate, p.commentsQuantity,  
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
func (f *DBModel) AddPost(theme, text string, images []string, categories []string, userID string, dateCreate time.Time) (*models.Post, error) {
	joinedCats := strings.Join(categories, ";")

	var strOfImages sql.NullString
	if len(images) != 0 {
		strOfImages.String = strings.Join(images, ",")
		strOfImages.Valid = true
	}

	postID, err := helpers.GenerateNewUUID()
	if err != nil {
		return nil, err
	}

	q := `INSERT INTO posts (id, theme, content, images, categories, userID, dateCreate, commentsQuantity) VALUES (?,?,?,?,?,?,?,?)`
	_, err = f.DB.Exec(q, postID, theme, text, strOfImages, joinedCats, userID, dateCreate, 0)
	if err != nil {
		return nil, err
	}

	author := models.User{
		ID: userID,
	}
	content := models.Content{
		Author:     &author,
		Text:       text,
		Images:     images,
		DateCreate: dateCreate,
	}
	post := models.Post{
		ID:               postID,
		Theme:            theme,
		Content:          content,
		Categories:       categories,
		Comments:         nil,
		CommentsQuantity: 0,
	}

	return &post, nil
}

/*
search in the DB a post by the given ID
*/
func (f *DBModel) GetPostByID(id string, userID string) (*models.Post, error) {
	post := &models.Post{}
	post.Content.Likes = make([]int, models.N_REACTIONS)
	post.Content.Author = &models.User{}
	categories := ""
	var images sql.NullString

	row := f.DB.QueryRow(SelectPostByIDQuery, userID, userID, id)

	// parse the row with fields:
	// p.id, p.theme, p.content, p.images, p.categories, p.userID, u.userName, u.dateCreate, p.dateCreate, p.commentsQuantity,
	// count(CASE WHEN pl.like THEN TRUE END), count(CASE WHEN NOT pl.like THEN TRUE END)
	// (CASE WHEN p.id IN (SELECT messageID FROM posts_likes pl  WHERE pl.userID = ? AND pl.like=true)  THEN 1
	// 			      WHEN p.id IN (SELECT messageID FROM posts_likes pl  WHERE pl.userID = ? AND pl.like=false) THEN 0
	// 				  ELSE -1 END)
	err := row.Scan(&post.ID, &post.Theme,
		&post.Content.Text, &images, &categories,
		&post.Content.Author.ID, &post.Content.Author.Username, &post.Content.Author.DateCreate,
		&post.Content.DateCreate, &post.CommentsQuantity,
		&post.Content.Likes[models.LIKE], &post.Content.Likes[models.DISLIKE],
		&post.Content.UserReaction,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, models.ErrNoRecord
		}
		return nil, err
	}

	post.Content.Images = getImagesArray(images)
	post.Categories = strings.Split(categories, ";")

	if post.CommentsQuantity > 0 {
		post.Comments, err = f.GetCommentsByPostID(id, userID, 10, 0)
		if err != nil {
			return nil, err
		}
	}

	return post, nil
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
func (f *DBModel) GetPosts(filter *models.Filter, userIDForReaction string, limit, offset int) ([]*models.Post, error) {
	condition := ""
	var arguments []any
	v := reflect.ValueOf(*filter)
	for _, field := range reflect.VisibleFields(reflect.TypeOf(*filter)) {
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
returns posts that have the given category
*/
func (f *DBModel) GetPostsByCategory(category string, userIDForReaction string, limit, offset int) ([]*models.Post, error) {
	condition := ` WHERE p.id IN (SELECT postID FROM post_categories pc  WHERE pc.categoryID = ?) `
	arguments := []any{category}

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
		post, author, err := scanRowForPosts(rows)
		if err != nil {
			return nil, err
		}
		addNewPostStruct(&posts, post, author, authors)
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
scans and prefilles an item of modelPost for getPosts
*/
func scanRowForPosts(rows *sql.Rows) (*models.Post, *models.User, error) {
	post := &models.Post{}
	post.Content.Likes = make([]int, models.N_REACTIONS)
	author := &models.User{}
	var images sql.NullString
	categories := ""

	// parse the row with fields:
	// p.id, p.theme, p.content, p.images, p.categories, p.userID, u.userName, u.dateCreate, p.dateCreate, p.commentsQuantity,
	// count(CASE WHEN pl.like THEN TRUE END), count(CASE WHEN NOT pl.like THEN TRUE END),
	// (CASE WHEN ul.like is NULL THEN -1 WHEN ul.like THEN 1 WHEN NOT  ul.like THEN 0 END)
	err := rows.Scan(&post.ID, &post.Theme, &post.Content.Text, &images, &categories,
		&author.ID, &author.Username, &author.DateCreate,
		&post.Content.DateCreate, &post.CommentsQuantity,
		&post.Content.Likes[models.LIKE], &post.Content.Likes[models.DISLIKE],
		&post.Content.UserReaction,
	)
	if err != nil {
		return nil, nil, err
	}

	post.Content.Images = getImagesArray(images)

	return post,  author, err
}

/*
creates an item of modelPost type and addes it to the slice. Used in the getPostsByCondition function
*/
func addNewPostStruct(posts *[]*models.Post, post *models.Post, author *models.User, authors map[string]*models.User) {

	// find out if the author in the current row is found before, if yes, keep that previouse one
	if existingAuthor, ok := authors[author.ID]; ok {
		post.Content.Author = existingAuthor
	} else {
		post.Content.Author = author
		authors[author.ID] = author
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
