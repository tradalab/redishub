package svc

import (
	"context"
	"testing"

	"github.com/tradalab/scorix/auth/identity"
	scorixsqlx "github.com/tradalab/scorix/module/sqlx"

	"github.com/tradalab/rdms/internal/model"
)

func TestDeletedUsersAreForgottenDurablyAndRetriedUntilRedishubCanForgetThem(t *testing.T) {
	db := migratedDB(t)
	conn := func() scorixsqlx.Conn { return db }
	ctx := context.Background()
	deleted := identity.Event{Type: identity.EventUserDeleted, User: "u1"}

	events := &IdentityEvents{}
	sink := events.Hooks().Durable[ForgetSink]
	if sink == nil {
		t.Fatalf("no durable sink is named %s", ForgetSink)
	}
	if err := sink(ctx, deleted); err == nil {
		t.Fatal("a delete that arrived before start-up was acknowledged, so the outbox will not retry it")
	}

	db.MustExec(`INSERT INTO user_setting (id, user_id, name, value) VALUES ('s1', 'user:u1', 'theme', 'dark'), ('s2', 'user:u2', 'theme', 'light')`)
	events.Attach(&ServiceContext{UserSettingModel: model.NewUserSettingModel(conn)})
	for range 2 {
		if err := sink(ctx, deleted); err != nil {
			t.Fatalf("forgetting a deleted user failed: %v", err)
		}
	}
	if err := sink(ctx, identity.Event{Type: identity.EventUserDisabled, User: "u2"}); err != nil {
		t.Fatal(err)
	}
	var left []string
	if err := db.Select(&left, `SELECT user_id FROM user_setting`); err != nil {
		t.Fatal(err)
	}
	if len(left) != 1 || left[0] != "user:u2" {
		t.Fatalf("user_setting holds %v after deleting u1, want only user:u2", left)
	}

	db.MustExec(`DROP TABLE user_setting`)
	if err := sink(ctx, deleted); err == nil {
		t.Fatalf("a failed cleanup returned %v, so the outbox would mark it delivered", err)
	}
}
