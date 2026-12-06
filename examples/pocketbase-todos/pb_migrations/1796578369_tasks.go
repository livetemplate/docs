package pb_migrations

import (
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	m "ganigeorgiev.com/pocketbase/pocketbase/migrations"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/types"
)

func init() {
	m.Register(func(app core.App) error {
		users, err := app.FindCollectionByNameOrId("users")
		if err != nil {
			return err
		}
		tasks := core.NewBaseCollection("tasks")
		owner := types.Pointer("owner = @request.auth.id")
		tasks.ListRule, tasks.ViewRule, tasks.DeleteRule = owner, owner, owner
		tasks.CreateRule = types.Pointer("@request.auth.id != '' && owner = @request.auth.id")
		// The owner cannot give a task to someone else.
		tasks.UpdateRule = types.Pointer("owner = @request.auth.id && (@request.body.owner:isset = false || @request.body.owner = @request.auth.id)")
		tasks.Fields.Add(
			&core.TextField{Name: "title", Required: true},
			&core.BoolField{Name: "done"},
			&core.RelationField{Name: "owner", CollectionId: users.Id, MaxSelect: 1, Required: true, CascadeDelete: true},
			&core.AutodateField{Name: "created", OnCreate: true},
		)
		return app.Save(tasks)
	}, func(app core.App) error {
		tasks, err := app.FindCollectionByNameOrId("tasks")
		if err != nil {
			return err
		}
		return app.Delete(tasks)
	})
}
