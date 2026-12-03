package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestThePostsIndexListsPosts(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.Post, func(p *models.Post) { p.Title = "Hello World" })

	client.Get("/posts").
		AssertOK().
		AssertViewIs("posts.index").
		AssertViewHas("Posts.0.Title", "Hello World").
		AssertSee("Hello World")
}

func TestTheCreatePostPageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/posts/create").AssertOK().AssertViewIs("posts.create")
}

func TestAPostCanBeCreated(t *testing.T) {
	client := tests.New(t)

	response := client.Post("/posts", url.Values{
		"title": {"Hello World"},
		"body":  {"First post body."},
	})

	client.AssertDatabaseHas("posts", db.Values{"title": "Hello World", "body": "First post body."})

	post, err := model.Query[models.Post]().WhereEq("title", "Hello World").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	response.AssertRedirect(fmt.Sprintf("/posts/%d", post.ID))
}

func TestCreatingAPostRequiresATitleAndBody(t *testing.T) {
	client := tests.New(t)

	client.Post("/posts", url.Values{"title": {""}, "body": {""}}).
		AssertInvalid("title", "body")

	client.AssertDatabaseCount("posts", 0)
}

func TestAPostCanBeShown(t *testing.T) {
	client := tests.New(t)
	post := client.Create(factories.Post)

	client.Get(fmt.Sprintf("/posts/%d", post.ID)).
		AssertOK().
		AssertViewIs("posts.show").
		AssertViewHas("Post.Title", post.Title).
		AssertSee(post.Body)
}

func TestAMissingPostReturnsNotFound(t *testing.T) {
	client := tests.New(t)

	client.Get("/posts/999999").AssertNotFound()
}

func TestTheEditPostPageRenders(t *testing.T) {
	client := tests.New(t)
	post := client.Create(factories.Post)

	client.Get(fmt.Sprintf("/posts/%d/edit", post.ID)).
		AssertOK().
		AssertViewIs("posts.edit").
		AssertViewHas("Post.ID", post.ID).
		AssertSee(post.Title)
}

func TestAPostCanBeUpdated(t *testing.T) {
	client := tests.New(t)
	post := client.Create(factories.Post)

	client.Put(fmt.Sprintf("/posts/%d", post.ID), url.Values{
		"title": {"Updated title"},
		"body":  {"Updated body."},
	}).AssertRedirect(fmt.Sprintf("/posts/%d", post.ID))

	client.AssertDatabaseHas("posts", db.Values{"id": post.ID, "title": "Updated title", "body": "Updated body."})
}

func TestUpdatingAPostValidatesInput(t *testing.T) {
	client := tests.New(t)
	post := client.Create(factories.Post)

	client.Put(fmt.Sprintf("/posts/%d", post.ID), url.Values{"title": {""}, "body": {"Still here."}}).
		AssertInvalid("title")

	client.AssertDatabaseHas("posts", db.Values{"id": post.ID, "title": post.Title})
}

func TestAPostCanBeDeleted(t *testing.T) {
	client := tests.New(t)
	post := client.Create(factories.Post)

	client.Delete(fmt.Sprintf("/posts/%d", post.ID)).AssertRedirect("/posts")

	client.AssertDatabaseMissing("posts", db.Values{"id": post.ID})
}
