package models

import "testing"

func TestValidateEnvironment(t *testing.T) {
	cases := []struct {
		env     Environment
		wantErr bool
	}{
		{"", false},
		{EnvironmentProd, false},
		{EnvironmentDev, false},
		{"staging", true},
	}
	for _, c := range cases {
		f := Favorite{Label: "x", Type: FavoriteTypeSSM, LocalPort: 1, RemotePort: 1, Environment: c.env}
		if err := f.Validate(); (err != nil) != c.wantErr {
			t.Errorf("Validate() with environment %q: err = %v, wantErr %v", c.env, err, c.wantErr)
		}
	}
}
