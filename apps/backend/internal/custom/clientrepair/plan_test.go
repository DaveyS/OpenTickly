package clientrepair

import (
	"testing"

	"opentoggl/backend/apps/backend/internal/testsupport/pgtest"

	"github.com/jackc/pgx/v5/pgxpool"
)

// mergedProjectFixture recreates the damage on tickly.dssystems.nl: one
// "Algemeen" project of Happy Kids that also holds Arx Groep's imported entries.
func mergedProjectFixture(t *testing.T) *pgxpool.Pool {
	t.Helper()
	db := pgtest.OpenEphemeral(t)
	_, err := db.Pool.Exec(t.Context(), `
		insert into tenant_organizations(name) values ('Org');
		insert into tenant_workspaces(organization_id,name) values (1,'Target');
		insert into identity_users(email,full_name,password_hash,api_token,state,product_emails_disable_code,weekly_report_disable_code)
		values ('self@example.com','Davey','hash','token','active','product','weekly');
		insert into catalog_clients(id,workspace_id,name) values (10,1,'Happy Kids'),(20,1,'Arx Groep');
		insert into catalog_projects(id,workspace_id,client_id,name) values (100,1,10,'Algemeen'),(200,1,20,'Website');
		insert into catalog_project_users(project_id,user_id,role) values (100,1,'admin');
		insert into catalog_tasks(id,workspace_id,project_id,name) values (1000,1,100,'Overleg'),(1001,1,100,'Support');
		insert into tracking_time_entries(workspace_id,user_id,client_id,project_id,task_id,description,start_time,stop_time,duration_seconds,created_with)
		values
			(1,1,10,100,1000,'hk',     '2026-11-02 09:00Z','2026-11-02 10:00Z',3600,'time_entries_csv'),
			(1,1,20,100,1000,'arx 1',  '2026-11-02 10:00Z','2026-11-02 11:00Z',3600,'time_entries_csv'),
			(1,1,20,100,1001,'arx 2',  '2026-11-03 10:00Z','2026-11-03 11:00Z',3600,'time_entries_csv'),
			(1,1,20,100,null,'arx 3',  '2026-11-04 10:00Z','2026-11-04 11:00Z',3600,'time_entries_csv'),
			(1,1,20,200,null,'arx web','2026-11-04 12:00Z','2026-11-04 13:00Z',3600,'time_entries_csv'),
			(1,1,20,100,null,'by hand','2026-11-05 10:00Z','2026-11-05 11:00Z',3600,'webapp');
	`)
	if err != nil {
		t.Fatal(err)
	}
	return db.Pool
}

func TestBuildPlanListsImportedEntriesOnAnotherClientsProject(t *testing.T) {
	pool := mergedProjectFixture(t)

	plan, err := BuildPlan(t.Context(), pool)
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Groups) != 1 {
		t.Fatalf("got %d groups, want 1: %+v", len(plan.Groups), plan.Groups)
	}
	group := plan.Groups[0]
	if group.ProjectID != 100 || *group.ProjectClientName != "Happy Kids" || *group.EntryClientName != "Arx Groep" {
		t.Fatalf("wrong group: %+v", group)
	}
	if group.Entries != 3 {
		t.Fatalf("group has %d entries, want 3", group.Entries)
	}
	if len(group.TaskIDs) != 2 || group.TaskIDs[0] != 1000 || group.TaskIDs[1] != 1001 {
		t.Fatalf("group tasks = %v, want [1000 1001]", group.TaskIDs)
	}
	if plan.OtherSourceEntries != 1 {
		t.Fatalf("other-source entries = %d, want 1", plan.OtherSourceEntries)
	}
}
