package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/types"
)

// setup creates the todos collection and the seed accounts on first start.
func setup(app core.App) error {
	users, err := app.FindCollectionByNameOrId("users")
	if err != nil {
		return fmt.Errorf("users collection: %w", err)
	}
	if d := os.Getenv("PB_TOKEN_DURATION"); d != "" {
		secs, err := strconv.ParseInt(d, 10, 64)
		if err != nil {
			return fmt.Errorf("PB_TOKEN_DURATION: %w", err)
		}
		users.AuthToken.Duration = secs
		if err := app.Save(users); err != nil {
			return err
		}
	}

	if _, err := app.FindCollectionByNameOrId("todos"); err != nil {
		todos := core.NewBaseCollection("todos")
		ownerRule := types.Pointer("owner = @request.auth.id")
		todos.ListRule, todos.ViewRule, todos.UpdateRule, todos.DeleteRule = ownerRule, ownerRule, ownerRule, ownerRule
		todos.CreateRule = types.Pointer("@request.auth.id != '' && owner = @request.auth.id")
		todos.Fields.Add(
			&core.TextField{Name: "title", Required: true},
			&core.BoolField{Name: "done"},
			&core.RelationField{Name: "owner", CollectionId: users.Id, MaxSelect: 1, Required: true},
			&core.AutodateField{Name: "created", OnCreate: true},
		)
		todos.AddIndex("idx_todos_owner_created", false, "owner, created", "")
		if err := app.Save(todos); err != nil {
			return fmt.Errorf("create todos collection: %w", err)
		}
	}

	for _, cred := range splitList(os.Getenv("SEED_USERS")) {
		if err := ensureAccount(app, "users", cred); err != nil {
			return err
		}
	}
	if cred := os.Getenv("SEED_SUPERUSER"); cred != "" {
		if err := ensureAccount(app, core.CollectionNameSuperusers, cred); err != nil {
			return err
		}
	}
	return nil
}

func ensureAccount(app core.App, collection, cred string) error {
	email, password, ok := strings.Cut(cred, ":")
	if !ok {
		return fmt.Errorf("seed account %q: want email:password", cred)
	}
	if _, err := app.FindAuthRecordByEmail(collection, email); err == nil {
		return nil
	}
	col, err := app.FindCollectionByNameOrId(collection)
	if err != nil {
		return err
	}
	rec := core.NewRecord(col)
	rec.SetEmail(email)
	rec.SetPassword(password)
	if err := app.Save(rec); err != nil {
		return fmt.Errorf("seed %s %s: %w", collection, email, err)
	}
	return nil
}

func splitList(s string) []string {
	var out []string
	for _, part := range strings.Split(s, ",") {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}
	return out
}
