package seed

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestEnvironmentsFollowThePlan(t *testing.T) {
	want := map[string]string{"Production": "critical", "DR": "critical", "UAT": "high", "Development": "medium", "Test": "medium"}
	if len(Environments) != len(want) {
		t.Fatalf("want %d environments, got %d", len(want), len(Environments))
	}
	for _, e := range Environments {
		if want[e.Name] != e.Severity {
			t.Errorf("%s: severity %s, want %s", e.Name, e.Severity, want[e.Name])
		}
	}
}

func TestSettingsAreJSON(t *testing.T) {
	for _, s := range Settings {
		if !json.Valid([]byte(s.Value)) {
			t.Errorf("%s: %q is not JSON", s.Key, s.Value)
		}
	}
}

func TestSQLIsRepeatable(t *testing.T) {
	for _, line := range strings.Split(strings.TrimSpace(SQL()), "\n") {
		// An insert that keeps what is there, or an update only of a value nobody has changed.
		guarded := strings.HasPrefix(line, "UPDATE") && strings.Contains(line, "updated_by IS NULL")
		if !strings.Contains(line, "ON CONFLICT") && !guarded {
			t.Errorf("not repeatable: %s", line)
		}
	}
}

// Email starts off: the plan is to test with it disabled (docs/product/alerts.md).
func TestEmailStartsDisabled(t *testing.T) {
	for _, s := range Settings {
		if s.Key == "email.enabled" {
			if s.Value != "false" {
				t.Fatalf("email.enabled seeds as %s", s.Value)
			}
			return
		}
	}
	t.Fatal("email.enabled is not seeded")
}

func TestLocationsAreDialogFinanceSites(t *testing.T) {
	var sites []string
	if err := json.Unmarshal([]byte(Locations), &sites); err != nil {
		t.Fatal(err)
	}
	if strings.Join(sites, "|") != "DFHO - Head Office|BCP - Nugegoda|DFKA - Kandy" {
		t.Fatalf("got %v", sites)
	}
	if !strings.Contains(SQL(), `value = '["Head Office"]'::jsonb`) {
		t.Fatal("the seed must replace only the untouched first location")
	}
}

// Departments fill an empty list only, so a department someone removes from a
// full list stays removed.
func TestDepartmentsFillOnlyAnEmptyList(t *testing.T) {
	sql := SQL()
	if !strings.Contains(sql, "WHERE NOT EXISTS (SELECT 1 FROM departments)") {
		t.Fatal("departments must be added only while the list is empty")
	}
	for _, d := range []string{"'IT'", "'HR'", "'Cyber Security'", "'Finance'"} {
		if !strings.Contains(sql, d) {
			t.Errorf("department %s missing", d)
		}
	}
}
