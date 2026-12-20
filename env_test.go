package monitoring

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSetEnv(t *testing.T) {
	tests := []struct {
		name   string
		before *string
		value  string
		create bool
		want   *string
	}{
		{"replaces the value in place", ptr("A=1\nEKLUNDLABS_MONITORING_KEY=old\nB=2\n"), "new", true, ptr("A=1\nEKLUNDLABS_MONITORING_KEY=new\nB=2\n")},
		{"adds the name at the end", ptr("A=1"), "new", true, ptr("A=1\nEKLUNDLABS_MONITORING_KEY=new\n")},
		{"creates the file", nil, "new", true, ptr("EKLUNDLABS_MONITORING_KEY=new\n")},
		{"leaves a missing file missing", nil, "", false, nil},
		{"names the variable without a value", ptr("A=1\n"), "", false, ptr("A=1\nEKLUNDLABS_MONITORING_KEY=\n")},
		{"keeps a value the file already has", ptr("EKLUNDLABS_MONITORING_KEY=kept\n"), "", false, ptr("EKLUNDLABS_MONITORING_KEY=kept\n")},
		{"doesn't touch a longer name", ptr("EKLUNDLABS_MONITORING_KEY_OLD=x\n"), "new", true, ptr("EKLUNDLABS_MONITORING_KEY_OLD=x\nEKLUNDLABS_MONITORING_KEY=new\n")},
		{"writes a value with a dollar sign as it is", ptr("EKLUNDLABS_MONITORING_KEY=old\n"), "a$1b", true, ptr("EKLUNDLABS_MONITORING_KEY=a$1b\n")},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), ".env")
			if test.before != nil {
				if err := os.WriteFile(path, []byte(*test.before), 0o600); err != nil {
					t.Fatal(err)
				}
			}

			if err := setEnv(path, keyName, test.value, test.create); err != nil {
				t.Fatal(err)
			}

			got, err := os.ReadFile(path)
			if test.want == nil {
				if !os.IsNotExist(err) {
					t.Fatalf("the file exists: %q", got)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != *test.want {
				t.Errorf("got %q, want %q", got, *test.want)
			}
		})
	}
}

func ptr(s string) *string { return &s }
