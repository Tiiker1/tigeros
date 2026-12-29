package runtime

import "testing"

func TestValidateImageRef(t *testing.T) {
	valid := []string{
		"nginx:latest",
		"ghcr.io/example/app:1.2.3",
		"redis@sha256:0123456789abcdef",
		"my_image",
	}
	for _, v := range valid {
		if err := ValidateImageRef(v); err != nil {
			t.Fatalf("expected valid %q: %v", v, err)
		}
	}
	invalid := []string{"", "bad image", "nginx:latest;rm -rf /", "$(whoami)", "-bad", "foo..bar"}
	for _, v := range invalid {
		if err := ValidateImageRef(v); err == nil {
			t.Fatalf("expected invalid %q", v)
		}
	}
}

func TestValidateSpec(t *testing.T) {
	base := Spec{
		AppID:         "app1",
		Name:          "my-app",
		Image:         "nginx:latest",
		Env:           map[string]string{"FOO": "bar"},
		CPUMillis:     500,
		MemoryMB:      256,
		RestartPolicy: "unless-stopped",
	}
	if err := ValidateSpec(base); err != nil {
		t.Fatalf("valid spec rejected: %v", err)
	}

	bad := base
	bad.Env = map[string]string{"BAD-KEY": "x"}
	if err := ValidateSpec(bad); err == nil {
		t.Fatalf("expected bad env key error")
	}

	bad2 := base
	bad2.Image = "nginx;echo hi"
	if err := ValidateSpec(bad2); err == nil {
		t.Fatalf("expected bad image error")
	}

	bad3 := base
	bad3.RestartPolicy = "sometimes"
	if err := ValidateSpec(bad3); err == nil {
		t.Fatalf("expected bad restart policy")
	}

	bad4 := base
	bad4.CPUMillis = 4001
	if err := ValidateSpec(bad4); err == nil {
		t.Fatalf("expected cpu limit error")
	}

	bad5 := base
	bad5.MemoryMB = 16
	if err := ValidateSpec(bad5); err == nil {
		t.Fatalf("expected memory limit error")
	}
}
