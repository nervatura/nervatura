package driver

import "testing"

func Test_registerDriver(t *testing.T) {
	type args struct {
		driverName string
		driverType string
	}
	tests := []struct {
		name string
		args args
	}{
		{
			name: "sql",
			args: args{
				driverName: "sql",
				driverType: "sql",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			registerDriver(tt.args.driverName, tt.args.driverType)
		})
	}
}

func TestGetDrivers(t *testing.T) {
	t.Run("empty drivers", func(t *testing.T) {
		oldDrivers := Drivers
		defer func() { Drivers = oldDrivers }()
		Drivers = make(map[string]string)

		got := GetDrivers()
		if len(got) != 0 {
			t.Errorf("GetDrivers() = %v, want empty slice", got)
		}
	})

	t.Run("multiple drivers", func(t *testing.T) {
		oldDrivers := Drivers
		defer func() { Drivers = oldDrivers }()
		Drivers = map[string]string{
			"postgres": "postgres",
			"mysql":    "mysql",
			"sqlite":   "sqlite",
		}

		got := GetDrivers()
		if len(got) != 3 {
			t.Errorf("GetDrivers() len = %d, want 3", len(got))
		}
		// Check all drivers are present
		driverMap := make(map[string]bool)
		for _, d := range got {
			driverMap[d] = true
		}
		for driver := range Drivers {
			if !driverMap[driver] {
				t.Errorf("GetDrivers() missing driver: %s", driver)
			}
		}
	})
}
