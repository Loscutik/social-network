package sqlite

import (
	"fmt"
	"testing"

	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/models"
)

func TestDeletePost(t *testing.T) {
	db, err := openDatabase(DBFileName)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	f := DBModel{db}

	q := `DELETE FROM posts  WHERE id=3`
	res, err := f.DB.Exec(q)
	if err != nil {
		t.Fatal(err)
	}

	postID, err := res.RowsAffected()
	if err != nil {
		t.Fatal(err)
	}

	fmt.Printf("---id=%d-------\n", postID)
}

func TestInsertPost(t *testing.T) {
	db, err := openDatabase(DBFileName)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	f := DBModel{db}
	author := models.User{
		ID: "1",
	}
	content := models.Content{
		Author: &author,
		Text:   "it's content1",
		Images: []string{},
	}
	post := &models.Post{
		Content: content,
		Theme:      "theme1",
		Categories: []string{"cat1", "cat2"},
	}
	post, err = f.AddPost(post)
	if err != nil {
		t.Fatal(err)
	}

	fmt.Printf("---id=%s-------\n", post)
}

func TestGetPostsByCondition(t *testing.T) {
	db, err := openDatabase(DBFileName)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	f := DBModel{db}

	fmt.Println("------------check reaction of user id 3 --------------------")
	posts, err := f.getPostsByCondition("", nil, "3", 30, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, post := range posts {
		fmt.Printf("%s\n", post.String())
	}
	for _, post := range posts {
		if post.Content.UserReaction != -1 {
			t.Fatalf("for the user with id=3: it is expected to be no reaction, ther is a reaction to the post with id=%s", post.ID)
		}
	}

	fmt.Println("------------check reaction of user id 2 --------------------")
	posts, err = f.getPostsByCondition("", nil, "2", 20, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, post := range posts {
		fmt.Printf("%s\n", post.String())
	}
	for _, post := range posts {
		if !(post.ID == "2" || post.ID == "3" || post.ID == "4") && post.Content.UserReaction != -1 {
			t.Fatalf("for the user with id=2: it is expected to be no reaction for the all posts except for id=2, 3 or 4 , ther is a reaction to the post with id=%s", post.ID)
		}
		if post.ID == "2" && post.Content.UserReaction != 1 {
			t.Fatalf("for the user with id=2: it is expected like (reaction = 1 ) for the posts  id=2, ther is a reaction %d to the post", post.Content.UserReaction)
		}
		if (post.ID == "3" || post.ID == "4") && post.Content.UserReaction != 0 {
			t.Fatalf("for the user with id=2: it is expected dislike (reaction = 0 ) for the posts  id=3 or 4, ther is a reaction %d to the post id %s", post.Content.UserReaction, post.ID)
		}
	}
}

func BenchmarkGetPostsByCondition(b *testing.B) {
	db, err := openDatabase(DBFileName)
	if err != nil {
		b.Fatal(err)
	}
	defer db.Close()
	f := DBModel{db}

	posts, err := f.getPostsByCondition("", nil, "3", 20, 0)
	if err != nil {
		b.Fatal(err)
	}

	for _, post := range posts {
		if post.Content.UserReaction != -1 {
			b.Fatalf("for the user with id=3: it is expected to be no reaction, ther is a reaction to the post with id=%s", post.ID)
		}
	}

	posts, err = f.getPostsByCondition("", nil, "2", 20, 0)
	if err != nil {
		b.Fatal(err)
	}

	for _, post := range posts {
		if !(post.ID == "2" || post.ID == "3" || post.ID == "4") && post.Content.UserReaction != -1 {
			b.Fatalf("for the user with id=2: it is expected to be no reaction for the all posts except for id=2, 3 or 4 , ther is a reaction to the post with id=%s", post.ID)
		}
		if post.ID == "2" && post.Content.UserReaction != 0 {
			b.Fatalf("for the user with id=2: it is expected like (reaction = 0 ) for the posts  id=2, ther is a reaction %d to the post", post.Content.UserReaction)
		}
		if (post.ID == "3" || post.ID == "4") && post.Content.UserReaction != 1 {
			b.Fatalf("for the user with id=2: it is expected dislike (reaction = 1 ) for the posts  id=3 or 4, ther is a reaction %d to the post id %s", post.Content.UserReaction, post.ID)
		}
	}
}

func TestGetPostsFilters(t *testing.T) {
	db, err := openDatabase(DBFileName)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	f := DBModel{db}

	fmt.Println("--get posts--")

	filter := models.Filter{
		AuthorID:      "",
		CategoryID:    nil,
		LikedByUserID: "",
	}
	posts, err := f.GetPosts(filter, "0", 20, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, post := range posts {
		fmt.Printf("%s\n", post.String())
	}

	fmt.Println("--get posts author 2--")
	filter = models.Filter{
		AuthorID:      "2",
		CategoryID:    nil,
		LikedByUserID: "",
	}
	posts, err = f.GetPosts(filter, "0", 20, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, post := range posts {
		fmt.Printf("%s\n", post.String())
	}

	fmt.Println("--get posts category 2--")
	filter = models.Filter{
		AuthorID:      "",
		CategoryID:    []string{"2"},
		LikedByUserID: "",
	}
	posts, err = f.GetPosts(filter, "0", 20, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, post := range posts {
		fmt.Printf("%s\n", post.String())
	}

	fmt.Println("--get posts liked by user 1--")
	filter = models.Filter{
		AuthorID:      "",
		CategoryID:    nil,
		LikedByUserID: "1",
	}
	posts, err = f.GetPosts(filter, "0", 20, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, post := range posts {
		fmt.Printf("%s\n", post.String())
	}
	fmt.Println("--get posts by author 1 category 2--")
	filter = models.Filter{
		AuthorID:      "1",
		CategoryID:    []string{"2"},
		LikedByUserID: "",
	}
	posts, err = f.GetPosts(filter, "0", 20, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, post := range posts {
		fmt.Printf("%s\n", post.String())
	}

	fmt.Println("--get posts liked by user 1 category 2--")
	filter = models.Filter{
		AuthorID:      "",
		CategoryID:    []string{"2"},
		LikedByUserID: "1",
	}
	posts, err = f.GetPosts(filter, "0", 20, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, post := range posts {
		fmt.Printf("%s\n", post.String())
	}

	fmt.Println("--get posts category 1,2--")
	filter = models.Filter{
		AuthorID:      "",
		CategoryID:    []string{"1", "2"},
		LikedByUserID: "",
	}
	posts, err = f.GetPosts(filter, "0", 20, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, post := range posts {
		fmt.Printf("%s\n", post.String())
	}
}

func TestGetPostsNumberPosts(t *testing.T) {
	db, err := openDatabase(DBFileName)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	f := DBModel{db}

	filter := models.Filter{
		AuthorID:      "",
		CategoryID:    nil,
		LikedByUserID: "",
	}

	fmt.Println("--get posts id <10 5posts--")
	posts, err := f.GetPosts(filter, "0", 5, 10)
	if err != nil {
		t.Fatal(err)
	}
	for _, post := range posts {
		fmt.Printf("%s\n", post.String())
	}

	fmt.Println("--get postsid <3 5posts: must be 2 posts--")
	posts, err = f.GetPosts(filter, "0", 5, 3)
	if err != nil {
		t.Fatal(err)
	}
	for _, post := range posts {
		fmt.Printf("%s\n", post.String())
	}

	fmt.Println("--get all posts (beforeId=0, postNumbers=0)--")
	posts, err = f.GetPosts(filter, "0", 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, post := range posts {
		fmt.Printf("%s\n", post.String())
	}

	fmt.Println("--get posts beforeId 0 (from the last one) 5 posts--")
	posts, err = f.GetPosts(filter, "0", 5, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, post := range posts {
		fmt.Printf("%s\n", post.String())
	}

	fmt.Println("--get the all posts after id 10 (postNumbers=0)--")
	posts, err = f.GetPosts(filter, "0", 10, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, post := range posts {
		fmt.Printf("%s\n", post.String())
	}
}

func TestGetPostsByCategory(t *testing.T) {
	db, err := openDatabase(DBFileName)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	f := DBModel{db}

	fmt.Println("--get posts cat 2--")

	posts, err := f.GetPostsByCategory("2", "0", 20, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, post := range posts {
		fmt.Printf("%s\n", post.String())
	}

	fmt.Println("--get posts cat 0--")

	posts, err = f.GetPostsByCategory("0", "0", 20, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, post := range posts {
		fmt.Printf("%s\n", post.String())
	}
}

func TestGetPostsLikedByUser(t *testing.T) {
	db, err := openDatabase(DBFileName)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	f := DBModel{db}

	fmt.Println("--get liked by user 1 --")

	posts, err := f.GetPostsLikedByUser("1", 20, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, post := range posts {
		fmt.Printf("%s\n", post.String())
	}

	fmt.Println("--get posts liked by user 2 --")

	posts, err = f.GetPostsLikedByUser("2", 20, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, post := range posts {
		fmt.Printf("%s\n", post.String())
	}

	fmt.Println("--get liked by user 0 --")

	posts, err = f.GetPostsLikedByUser("0", 20, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, post := range posts {
		fmt.Printf("%s\n", post.String())
	}
}

func TestGetPostByDI(t *testing.T) {
	db, err := openDatabase(DBFileName)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	f := DBModel{db}

	fmt.Println("--get post 1--")

	post, err := f.GetPostByID("1", "0")
	if err != nil {
		t.Fatal(err)
	}
	fmt.Printf("%s\n", post.String())

	fmt.Println("--get post 3--")

	post, err = f.GetPostByID("3", "0")
	if err != nil {
		t.Fatal(err)
	}
	fmt.Printf("%s\n", post.String())
}
