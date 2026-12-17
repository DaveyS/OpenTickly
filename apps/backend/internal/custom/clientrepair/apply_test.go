package clientrepair

import (
	"bytes"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

type repairState struct {
	arxEntryProjects string
	arxEntryTasks    string
	hkEntry          string
	byHandProject    int64
	csvMismatches    int
}

func readRepairState(t *testing.T, pool *pgxpool.Pool) repairState {
	t.Helper()
	var state repairState
	err := pool.QueryRow(t.Context(), `
		select
			(select string_agg(distinct p.name || ' / ' || coalesce(c.name, '-'), ', ')
				from tracking_time_entries e join catalog_projects p on p.id = e.project_id
				left join catalog_clients c on c.id = p.client_id
				where e.client_id = 20 and e.created_with = 'time_entries_csv' and e.project_id <> 200),
			(select string_agg(e.description || '=' || coalesce(k.name || ' / ' || kp.name, '-'), ', ' order by e.description)
				from tracking_time_entries e left join catalog_tasks k on k.id = e.task_id
				left join catalog_projects kp on kp.id = k.project_id
				where e.client_id = 20 and e.created_with = 'time_entries_csv' and e.project_id <> 200),
			(select p.name || ' / ' || k.name || ' / ' || kp.name
				from tracking_time_entries e join catalog_projects p on p.id = e.project_id
				join catalog_tasks k on k.id = e.task_id join catalog_projects kp on kp.id = k.project_id
				where e.description = 'hk'),
			(select project_id from tracking_time_entries where description = 'by hand'),
			(select count(*)::int from tracking_time_entries e join catalog_projects p on p.id = e.project_id
				where e.client_id is distinct from p.client_id and e.created_with = 'time_entries_csv')
	`).Scan(&state.arxEntryProjects, &state.arxEntryTasks, &state.hkEntry, &state.byHandProject, &state.csvMismatches)
	if err != nil {
		t.Fatal(err)
	}
	return state
}

func TestPreviewChangesNothing(t *testing.T) {
	pool := mergedProjectFixture(t)
	before := readRepairState(t, pool)

	resolutions, plan, err := Preview(t.Context(), pool)
	if err != nil {
		t.Fatal(err)
	}
	if readRepairState(t, pool) != before {
		t.Fatal("dry run changed data")
	}
	var report bytes.Buffer
	if err := WriteReport(&report, resolutions, plan); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`3 entries of client "Arx Groep" on project 100 "Algemeen" (client "Happy Kids") -> new project "Algemeen (Arx Groep)"`,
		`task 1000 "Overleg": copied as "Overleg (Arx Groep)"`,
		`task 1001 "Support": moves along`,
		`Left alone: 1 entries`,
	} {
		if !strings.Contains(report.String(), want) {
			t.Fatalf("report lacks %q:\n%s", want, report.String())
		}
	}
}

func TestApplyCreatesTheClientsOwnProject(t *testing.T) {
	pool := mergedProjectFixture(t)

	if _, _, err := Apply(t.Context(), pool); err != nil {
		t.Fatal(err)
	}
	state := readRepairState(t, pool)
	if state.arxEntryProjects != "Algemeen (Arx Groep) / Arx Groep" {
		t.Fatalf("Arx entries on %q", state.arxEntryProjects)
	}
	wantTasks := "arx 1=Overleg (Arx Groep) / Algemeen (Arx Groep), arx 2=Support / Algemeen (Arx Groep), arx 3=-"
	if state.arxEntryTasks != wantTasks {
		t.Fatalf("Arx entry tasks = %q, want %q", state.arxEntryTasks, wantTasks)
	}
	if state.hkEntry != "Algemeen / Overleg / Algemeen" {
		t.Fatalf("Happy Kids entry changed: %q", state.hkEntry)
	}
	if state.byHandProject != 100 {
		t.Fatalf("entry made by hand moved to project %d", state.byHandProject)
	}
	if state.csvMismatches != 0 {
		t.Fatalf("%d CSV entries still on another client's project", state.csvMismatches)
	}

	var members int
	err := pool.QueryRow(t.Context(), `
		select count(*)::int from catalog_project_users u join catalog_projects p on p.id = u.project_id
		where p.name = 'Algemeen (Arx Groep)'
	`).Scan(&members)
	if err != nil {
		t.Fatal(err)
	}
	if members != 1 {
		t.Fatalf("new project has %d members, want the source project's 1", members)
	}

	resolutions, _, err := Apply(t.Context(), pool)
	if err != nil {
		t.Fatal(err)
	}
	if len(resolutions) != 0 {
		t.Fatalf("second run still found %d groups", len(resolutions))
	}
}

func TestApplyReusesProjectTheUserAlreadyMade(t *testing.T) {
	pool := mergedProjectFixture(t)
	_, err := pool.Exec(t.Context(), `
		insert into catalog_projects(id,workspace_id,client_id,name) values (300,1,20,'Algemeen (Arx Groep)');
		insert into catalog_tasks(id,workspace_id,project_id,name) values (3000,1,300,'Overleg (Arx Groep)');
	`)
	if err != nil {
		t.Fatal(err)
	}

	resolutions, _, err := Apply(t.Context(), pool)
	if err != nil {
		t.Fatal(err)
	}
	if len(resolutions) != 1 || resolutions[0].TargetProjectID != 300 {
		t.Fatalf("resolutions = %+v, want one into project 300", resolutions)
	}
	wantTasks := "arx 1=Overleg (Arx Groep) / Algemeen (Arx Groep), arx 2=Support / Algemeen (Arx Groep), arx 3=-"
	if state := readRepairState(t, pool); state.arxEntryTasks != wantTasks {
		t.Fatalf("Arx entry tasks = %q, want %q", state.arxEntryTasks, wantTasks)
	}
	var projects, tasks int
	if err := pool.QueryRow(t.Context(), `select (select count(*) from catalog_projects), (select count(*) from catalog_tasks)`).
		Scan(&projects, &tasks); err != nil {
		t.Fatal(err)
	}
	if projects != 3 || tasks != 3 {
		t.Fatalf("%d projects and %d tasks, want 3 and 3 (nothing new created)", projects, tasks)
	}
}
