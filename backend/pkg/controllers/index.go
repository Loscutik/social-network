package controllers

import (
	"net/http"

	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/db/sqlite/models"
)

/*
type viewVarsMap map[string]any

// Home/Index page handler/controller
func Index(app *application.Application) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// var categories []*models.Category
		viewVars := make(viewVarsMap, 5)

		if r.URL.Path != "/" {
			errorhandle.NotFound(app, w, r)
			return
		}

		sess, userID := checkAuthenticated(r, &viewVars)

		// get all categories that have posts
		allCategories, err := getCategories(app, &viewVars)
		if err != nil {
			errorhandle.ServerError(app, w, r, "getting categories failed", err)
			return
		}

		filter, err := getFilters(r, &viewVars, allCategories, sess.User)
		if err != nil {
			errorhandle.ClientError(app, w, r, http.StatusBadRequest, fmt.Sprintf("getting filter failed: %v", err))
			return
		}

		posts, err := app.DBModel.GetPosts(filter, userID,0, 0)
		if err != nil {
			errorhandle.ServerError(app, w, r, "getting data from DB failed", err)
			return
		}

		createPostsPreview(posts)

		// set the data to the view
		viewVars["Posts"] = posts

		// render the view
		if err = app.View.Execute(w, viewVars); err != nil {
			errorhandle.ServerError(app, w, r, "template executing failed", err)
			return
		}
	}
}
*/

/*
	func getCategories(app *application.Application, viewVars *viewVarsMap) (allCategories []*models.Category, err error) {
		allCategories, err = app.DBModel.GetCategories()
		if err != nil {
			return nil, fmt.Errorf("getting data (set of categories) from DB failed: %w", err)
		}
		(*viewVars)["AllCategories"] = allCategories
		return
	}
*/
func getFilters(r *http.Request, user *models.User) (filter models.Filter, err error) {
	// get category filters
	uQ := r.URL.Query()

	// get author's filters
	if user != nil {
		if uQ.Get(F_AUTHORID) != "" {
			filter.AuthorID = user.ID
		}
		if uQ.Get(F_LIKEBY) != "" {
			filter.LikedByUserID = user.ID
		}
		if uQ.Get(F_DISLIKEBY) != "" {
			filter.DisLikedByUserID = user.ID
		}

	}
	return
}
