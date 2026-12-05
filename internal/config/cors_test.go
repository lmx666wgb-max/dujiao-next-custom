package config

import "testing"

func TestCORSConfigValidate(t *testing.T) {
	cases := []struct {
		name    string
		cfg     CORSConfig
		wantErr bool
	}{
		{
			name:    "wildcard without credentials is allowed",
			cfg:     CORSConfig{AllowedOrigins: []string{"*"}, AllowCredentials: false},
			wantErr: false,
		},
		{
			name:    "wildcard with credentials is rejected",
			cfg:     CORSConfig{AllowedOrigins: []string{"*"}, AllowCredentials: true},
			wantErr: true,
		},
		{
			name:    "explicit origins with credentials are allowed",
			cfg:     CORSConfig{AllowedOrigins: []string{"https://shop.example.com"}, AllowCredentials: true},
			wantErr: false,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := c.cfg.Validate()
			if (err != nil) != c.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %v", err, c.wantErr)
			}
		})
	}
}
