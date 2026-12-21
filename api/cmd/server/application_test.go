package main

import "testing"

func TestApplicationValidate(t *testing.T) {
	tests := []struct {
		name string
		app  Application
		want string
	}{
		{
			name: "valid",
			app:  Application{Role: "Engineer", Company: "Example", Status: "applied"},
		},
		{
			name: "role required",
			app:  Application{Company: "Example", Status: "applied"},
			want: "role is required",
		},
		{
			name: "company required",
			app:  Application{Role: "Engineer", Status: "applied"},
			want: "company is required",
		},
		{
			name: "status required",
			app:  Application{Role: "Engineer", Company: "Example"},
			want: "invalid status",
		},
		{
			name: "status invalid",
			app:  Application{Role: "Engineer", Company: "Example", Status: "unknown"},
			want: "invalid status",
		},
		{
			name: "whitespace role",
			app:  Application{Role: " \t ", Company: "Example", Status: "applied"},
			want: "role is required",
		},
		{
			name: "whitespace company",
			app:  Application{Role: "Engineer", Company: " \t ", Status: "applied"},
			want: "company is required",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := test.app.validate()
			if test.want == "" {
				if err != nil {
					t.Errorf("validate() error = %q, want nil", err)
				}
				return
			}
			if err == nil || err.Error() != test.want {
				t.Errorf("validate() error = %v, want %q", err, test.want)
			}
		})
	}
}
