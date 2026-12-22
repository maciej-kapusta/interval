package main

type cmdSpec struct {
	name string
	args []string
}

func inhibitorSpecs(goos string, lookPath func(string) (string, error)) []cmdSpec {
	var specs []cmdSpec
	switch goos {
	case "linux":
		if _, err := lookPath("systemd-inhibit"); err == nil {
			specs = append(specs, cmdSpec{
				name: "systemd-inhibit",
				args: []string{
					"--what=idle:sleep",
					"--who=interval",
					"--why=Interval workout in progress",
					"--mode=block",
					"sleep", "infinity",
				},
			})
		}
		if _, err := lookPath("gnome-session-inhibit"); err == nil {
			specs = append(specs, cmdSpec{
				name: "gnome-session-inhibit",
				args: []string{
					"--app-id=interval",
					"--reason=Interval workout in progress",
					"--inhibit=idle",
					"--inhibit=suspend",
					"--inhibit-only",
				},
			})
		}
	case "darwin":
		if _, err := lookPath("caffeinate"); err == nil {
			specs = append(specs, cmdSpec{
				name: "caffeinate",
				args: []string{"-dimsu"},
			})
		}
	}
	return specs
}
