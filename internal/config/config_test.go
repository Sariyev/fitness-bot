package config

import "testing"

// baseValid returns a config that passes non-production webapp validation.
func baseValid() *Config {
	return &Config{
		TelegramToken: "token",
		DBUser:        "u",
		DBPassword:    "p",
		DBName:        "db",
		DBHost:        "localhost",
		DBSSLMode:     "disable",
	}
}

func TestValidate_DevelopmentAllowsDummyAndDisableSSL(t *testing.T) {
	c := baseValid()
	c.AppEnv = "development"
	if err := c.Validate(RoleWebApp); err != nil {
		t.Fatalf("expected dev config to pass, got: %v", err)
	}
}

func TestValidate_ProductionRejectsDummyProvider(t *testing.T) {
	c := baseValid()
	c.AppEnv = "production"
	c.DBSSLMode = "require"
	// No Robokassa creds → Dummy provider would be selected → must fail.
	if err := c.Validate(RoleWebApp); err == nil {
		t.Fatal("expected production config without Robokassa to fail")
	}
}

func TestValidate_ProductionRejectsTestModeAndDisableSSL(t *testing.T) {
	c := baseValid()
	c.AppEnv = "production"
	c.RobokassaMerchantLogin = "login"
	c.RobokassaPassword1 = "p1"
	c.RobokassaPassword2 = "p2"
	c.RobokassaIsTest = true // not allowed in prod
	// DBSSLMode stays "disable" — also not allowed in prod.
	if err := c.Validate(RoleWebApp); err == nil {
		t.Fatal("expected production config with test mode / disabled SSL to fail")
	}
}

func TestValidate_ProductionValidPasses(t *testing.T) {
	c := baseValid()
	c.AppEnv = "production"
	c.DBSSLMode = "require"
	c.RobokassaMerchantLogin = "login"
	c.RobokassaPassword1 = "p1"
	c.RobokassaPassword2 = "p2"
	c.RobokassaIsTest = false
	if err := c.Validate(RoleWebApp); err != nil {
		t.Fatalf("expected valid production config to pass, got: %v", err)
	}
}
