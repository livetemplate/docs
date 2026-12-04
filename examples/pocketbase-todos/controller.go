package main

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"github.com/livetemplate/livetemplate"
)

// Controller holds the PocketBase app. It is shared by every session.
type Controller struct {
	app core.App
}

// State is the per-session view: who is signed in and their todos.
// LoginEmail keeps what was typed into the sign-in form across a failed try.
type State struct {
	Email      string
	Todos      []Todo
	LoginEmail string `lvt:"persist"`
}

type Todo struct {
	ID    string
	Title string
	Done  bool
}

// Mount loads the signed-in user's todos and subscribes the connection to
// the user's topic. The record hooks remount that topic, which runs Mount
// again, so Mount is the only place that loads todos.
func (c *Controller) Mount(state State, ctx *livetemplate.Context) (State, error) {
	if ctx.UserID() == "" {
		return State{LoginEmail: state.LoginEmail}, nil
	}
	if err := ctx.Subscribe(ctx.SelfTopic()); err != nil {
		return state, err
	}
	user, err := c.app.FindRecordById("users", ctx.UserID())
	if err != nil {
		return State{}, nil
	}
	todos, err := c.todos(ctx.UserID())
	return State{Email: user.Email(), Todos: todos}, err
}

// Login checks the credentials with PocketBase and stores its auth token in
// an HttpOnly cookie, which the authenticator reads on every request and on
// the WebSocket upgrade.
func (c *Controller) Login(state State, ctx *livetemplate.Context) (State, error) {
	state.LoginEmail = ctx.GetString("email")
	rec, err := c.app.FindAuthRecordByEmail("users", state.LoginEmail)
	if err != nil || !rec.ValidatePassword(ctx.GetString("password")) {
		ctx.SetFlash("error", "Wrong email or password")
		return state, nil
	}
	state.LoginEmail = ""
	token, err := rec.NewAuthToken()
	if err != nil {
		return state, err
	}
	if err := ctx.SetCookie(&http.Cookie{
		Name:     authCookie,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	}); err != nil {
		return state, err
	}
	return state, ctx.Redirect("", http.StatusSeeOther)
}

func (c *Controller) Logout(state State, ctx *livetemplate.Context) (State, error) {
	if err := ctx.DeleteCookie(authCookie); err != nil {
		return state, err
	}
	return State{}, ctx.Redirect("", http.StatusSeeOther)
}

// Add saves through PocketBase. It does not reload the list itself: the
// after-create hook remounts the owner's topic, which reaches this connection
// too. A blank title fails PocketBase's validation, and livetemplate shows its
// field errors under the matching inputs.
func (c *Controller) Add(state State, ctx *livetemplate.Context) (State, error) {
	uid := ctx.UserID()
	if uid == "" {
		return state, errors.New("sign in first")
	}
	col, err := c.app.FindCachedCollectionByNameOrId("todos")
	if err != nil {
		return state, err
	}
	rec := core.NewRecord(col)
	rec.Set("title", strings.TrimSpace(ctx.GetString("title")))
	rec.Set("owner", uid)
	return state, c.app.Save(rec)
}

func (c *Controller) Toggle(state State, ctx *livetemplate.Context) (State, error) {
	rec, err := c.ownTodo(ctx)
	if err != nil {
		return state, err
	}
	rec.Set("done", !rec.GetBool("done"))
	return state, c.app.Save(rec)
}

func (c *Controller) Delete(state State, ctx *livetemplate.Context) (State, error) {
	rec, err := c.ownTodo(ctx)
	if err != nil {
		return state, err
	}
	return state, c.app.Delete(rec)
}

func (c *Controller) ownTodo(ctx *livetemplate.Context) (*core.Record, error) {
	rec, err := c.app.FindRecordById("todos", ctx.GetString("id"))
	if err != nil || rec.GetString("owner") != ctx.UserID() {
		return nil, fmt.Errorf("todo not found")
	}
	return rec, nil
}

func (c *Controller) todos(uid string) ([]Todo, error) {
	recs, err := c.app.FindRecordsByFilter("todos", "owner = {:uid}", "created", 0, 0, map[string]any{"uid": uid})
	if err != nil {
		return nil, err
	}
	todos := make([]Todo, 0, len(recs))
	for _, r := range recs {
		todos = append(todos, Todo{ID: r.Id, Title: r.GetString("title"), Done: r.GetBool("done")})
	}
	return todos, nil
}
