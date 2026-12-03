package posts

import (
	"go.laravel.com/head"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type PostForm struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

func (f *PostForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(255)),
		rule.Field(&f.Body, rule.Required),
	)
}

type IndexPage struct {
	Posts []models.Post
}

type PostPage struct {
	Post models.Post
}

func Index(r *web.Request) *web.Response {
	posts, err := model.Query[models.Post]().Latest("created_at").OrderByDesc("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: "Posts"})

	return web.View("posts.index", IndexPage{Posts: posts})
}

func Create(r *web.Request) *web.Response {
	head.Merge(r, head.Head{Title: "New post"})

	return web.View("posts.create", PostPage{})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[PostForm]()
	if err != nil {
		return web.Fail(err)
	}

	post := models.Post{Title: form.Title, Body: form.Body}
	if err := model.Create(r, &post); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("posts.show", "post", &post).With("status", "Post created.")
}

func Show(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r, "post")
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: post.Title})

	return web.View("posts.show", PostPage{Post: post})
}

func Edit(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r, "post")
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: "Edit " + post.Title})

	return web.View("posts.edit", PostPage{Post: post})
}

func Update(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r, "post")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[PostForm]()
	if err != nil {
		return web.Fail(err)
	}

	post.Title = form.Title
	post.Body = form.Body
	if err := model.Save(r, &post); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("posts.show", "post", &post).With("status", "Post updated.")
}

func Destroy(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r, "post")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &post); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("posts.index").With("status", "Post deleted.")
}
