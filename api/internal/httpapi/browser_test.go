package httpapi

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/lnked/study/api/internal/auth"
	"github.com/lnked/study/api/internal/course"
	"github.com/lnked/study/api/internal/progress"
	"github.com/lnked/study/api/internal/runnerclient"
	"github.com/lnked/study/api/internal/testdb"
)

// This fixture never changes a learner's database or needs access to a mailbox.
func TestBrowserCourse(t *testing.T) {
	if os.Getenv("STUDY_BROWSER_TEST") != "true" {
		t.Skip("opt-in local browser test")
	}
	ctx := t.Context()
	db := testdb.New(t)
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	var code string
	service, err := auth.New(ctx, db, rand.Text()+rand.Text(), func(_ context.Context, _ string, v string) error { code = v; return nil })
	must(err)
	const email = "fixture@example.test"
	must(service.Request(ctx, email))
	_, token, err := service.Verify(ctx, email, code)
	must(err)
	must(service.Request(ctx, "new-student@example.test"))
	_, beginner, err := service.Verify(ctx, "new-student@example.test", code)
	must(err)
	account, err := service.Session(ctx, token)
	must(err)
	user := account.ID
	c := course.Catalog()
	store, err := progress.New(ctx, db, c)
	must(err)
	var ids []string
	for _, m := range c.Modules {
		for _, stage := range m.Stages {
			if stage.ID == "calculator" {
				_, err = db.Exec(ctx, "INSERT INTO study_calculator(account_id,source,passed) VALUES($1,'',true)", user)
			} else {
				_, err = db.Exec(ctx, "INSERT INTO study_assessments(account_id,stage_id,passed) VALUES($1,$2,true)", user, stage.ID)
			}
			must(err)
			for _, lesson := range stage.Lessons {
				ids = append(ids, lesson.ID)
				_, err = db.Exec(ctx, "INSERT INTO study_progress(account_id,lesson_id,completed) VALUES($1,$2,true)", user, lesson.ID)
				must(err)
			}
		}
	}
	login := Login{Dev: true, Origin: "http://127.0.0.1:5291", Service: service, Progress: store, AdminEmail: email}
	if socket := os.Getenv("STUDY_RUNNER_SOCKET"); socket != "" {
		client, err := runnerclient.New(socket)
		must(err)
		login.RunJob = client.RunJob
		login.Run = client.Run
	}
	server := httptest.NewServer(New(c, login))
	defer server.Close()
	data, err := json.Marshal(map[string]any{"api": server.URL, "token": token, "beginner": beginner, "ids": ids, "runner": login.RunJob != nil})
	must(err)
	cmd := exec.CommandContext(ctx, "node", "scripts/browser.mjs")
	cmd.Dir = "../../.."
	cmd.Stdin = strings.NewReader(string(data))
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "HOME=" + os.Getenv("HOME"), "CHROME_PATH=" + os.Getenv("CHROME_PATH")}
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	must(cmd.Run())
}
