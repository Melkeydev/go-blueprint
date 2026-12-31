package program

import (
	"fmt"
	"strings"
	"testing"
	"text/template"

	"github.com/melkeydev/go-blueprint/cmd/flags"
	"github.com/melkeydev/go-blueprint/cmd/template/framework"
)

func renderProjectTemplate(t *testing.T, p *Project, src []byte) string {
	t.Helper()
	tmpl, err := template.New("project").Parse(string(src))
	if err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	if err := tmpl.Execute(&out, p); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

func TestDevTarget(t *testing.T) {
	for _, tc := range []struct {
		driver       flags.Database
		service      string
		localAddress string
	}{
		{flags.Postgres, "psql_bp", "BLUEPRINT_DB_HOST=localhost"},
		{flags.MySql, "mysql_bp", "BLUEPRINT_DB_HOST=localhost"},
		{flags.Mongo, "mongo_bp", "BLUEPRINT_DB_HOST=localhost"},
		{flags.Redis, "redis_bp", "BLUEPRINT_DB_ADDRESS=localhost"},
		{flags.Scylla, "scylla_bp", "BLUEPRINT_DB_HOSTS=localhost:19042"},
		{flags.Sqlite, "", ""},
		{flags.None, "", ""},
	} {
		for _, docker := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/docker=%t", tc.driver, docker), func(t *testing.T) {
				p := &Project{
					DBDriver:        tc.driver,
					AdvancedOptions: map[string]bool{"docker": docker},
					OSCheck:         map[string]bool{"UnixBased": true},
				}
				makefile := renderProjectTemplate(t, p, framework.MakeTemplate())
				readme := renderProjectTemplate(t, p, framework.ReadmeTemplate())
				_, recipe, found := strings.Cut(makefile, "\ndev:\n")
				if found != (tc.service != "") {
					t.Fatalf("dev target present = %t, expected %t", found, tc.service != "")
				}
				if strings.Contains(readme, "make dev") != found {
					t.Fatal("README and Makefile disagree on dev availability")
				}
				if !found {
					return
				}

				p.createDockerMap()
				compose := renderProjectTemplate(t, p, p.DockerMap[tc.driver].templater.Docker())
				_, db, ok := strings.Cut(compose, "\n  "+tc.service+":\n")
				if !ok || !strings.Contains(db, "\n    healthcheck:") {
					t.Fatalf("missing database service or health check for %s", tc.service)
				}
				watch := "$(MAKE) watch"
				if docker {
					watch += " " + tc.localAddress
				}
				want := "\t@docker compose up --wait " + tc.service + "\n\t@" + watch + "\n"
				if !strings.HasPrefix(recipe, want) {
					t.Errorf("expected dev to wait for the database before running %q", watch)
				}
			})
		}
	}
}
