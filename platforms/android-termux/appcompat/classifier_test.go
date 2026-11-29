package appcompat

import "testing"

func TestClassifyNativeAndUserspaceComponents(t *testing.T) {
	host := Host{OS:"android", Architecture:"arm64", Android:true, Bionic:true, HasNode:true, HasPRoot:true}
	app := App{ID:"example", Components:[]Component{
		{Name:"frontend", Kind:StaticWeb},
		{Name:"api", Kind:NodeApp, Architecture:"arm64"},
		{Name:"worker", Kind:LinuxELF, OS:"linux", Architecture:"arm64", LibC:"glibc"},
	}}
	got := Classify(app, host)
	if !got.Installable { t.Fatal("expected app with supported components to be installable") }
	if got.Mode != Userspace { t.Fatalf("expected mixed app to require userspace compatibility, got %q", got.Mode) }
	if got.Components[0].Mode != Native || got.Components[1].Mode != Native || got.Components[2].Mode != Userspace {
		t.Fatalf("unexpected component modes: %#v", got.Components)
	}
	if got.Components[2].Isolation { t.Fatal("PRoot component must never claim isolation") }
}

func TestClassifyRejectsKernelRequirements(t *testing.T) {
	host := Host{OS:"android", Architecture:"arm64", Android:true, Bionic:true, HasNode:true}
	app := App{ID:"needs-mount", Components:[]Component{{
		Name:"service", Kind:NodeApp, Architecture:"arm64",
		Requires:Requirements{Mounts:true},
	}}}
	got := Classify(app, host)
	if got.Installable || got.Mode != Unsupported {
		t.Fatalf("kernel-dependent app must be rejected: %#v", got)
	}
}

func TestClassifyDoesNotGuessUnknownComponents(t *testing.T) {
	got := Classify(App{ID:"unknown", Components:[]Component{{Name:"mystery", Kind:"unknown"}}}, Host{})
	if got.Installable || got.Mode != Unsupported {
		t.Fatalf("unknown component must fail closed: %#v", got)
	}
}

func TestClassifyRejectsAndroidAPKAsService(t *testing.T) {
	got := Classify(App{ID:"apk", Components:[]Component{{Name:"mobile", Kind:AndroidAPK}}}, Host{Android:true})
	if got.Installable || got.Mode != Unsupported {
		t.Fatalf("APK must not be treated as a Linux service: %#v", got)
	}
}
