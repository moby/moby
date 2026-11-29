package compose

import (
	"path/filepath"
	"strings"
	"testing"
)

const sample = `
services:
  web:
    image: nginx:${TAG:-1.27}
    ports: ["80:80"]
    environment:
      - A=1
      - B=${B:-x}
    depends_on: [db]
  db:
    image: postgres:16
    volumes: ["${DATA}/db:/var/lib/postgresql/data"]
  dind:
    image: docker:dind
    privileged: true
`

func TestParseAndOrder(t *testing.T) {
	p, err := Parse([]byte(sample), map[string]string{"DATA": "/d"})
	if err != nil {
		t.Fatal(err)
	}
	if p.Services["web"].Image != "nginx:1.27" || p.Services["web"].Environment["B"] != "x" {
		t.Fatalf("interpolation failed: %+v", p.Services["web"])
	}
	if p.Services["db"].Volumes[0] != "/d/db:/var/lib/postgresql/data" {
		t.Fatalf("volume: %v", p.Services["db"].Volumes)
	}
	o, err := p.Order()
	if err != nil {
		t.Fatal(err)
	}
	pos := map[string]int{}
	for i, n := range o {
		pos[n] = i
	}
	if pos["db"] > pos["web"] {
		t.Fatalf("db must start before web: %v", o)
	}
}

func TestClassify(t *testing.T) {
	p, _ := Parse([]byte(sample), nil)
	if v := Classify(p.Services["web"]); v.Tier != Adapt {
		t.Fatalf("web (port 80) should be ADAPT, got %v", v)
	}
	if v := Classify(p.Services["db"]); v.Tier != Native {
		t.Fatalf("db should be NATIVE, got %v", v)
	}
	if v := Classify(p.Services["dind"]); v.Tier != Emulate {
		t.Fatalf("dind should be EMULATE, got %v", v)
	}
}

func TestErrors(t *testing.T) {
	if _, err := Parse([]byte("services:\n  a:\n    image: x\n    depends_on: [b]\n"), nil); err == nil {
		t.Fatal("unknown dependency must fail")
	}
	p, _ := Parse([]byte("services:\n  a:\n    image: x\n    depends_on: [b]\n  b:\n    image: y\n    depends_on: [a]\n"), nil)
	if _, err := p.Order(); err == nil {
		t.Fatal("cycle must fail")
	}
}

// Real Umbrel compose files shipped in the umbrel-on-android repo.
func TestUmbrelFixtures(t *testing.T) {
	files, _ := filepath.Glob("/home/claude/umbrel-on-android/packages/umbreld/source/modules/test-utilities/fixtures/*/*/docker-compose.yml")
	if len(files) == 0 {
		t.Skip("umbrel fixtures not present")
	}
	env := map[string]string{"APP_DATA_DIR": "/tmp/x", "APP_ID": "x", "APP_PORT": "3000"}
	for _, f := range files {
		p, err := ReadFile(f, env)
		if err != nil {
			t.Errorf("%s: %v", f, err)
			continue
		}
		for _, s := range p.Services {
			if s.ConfigOnly {
				continue
			}
			t.Logf("%s/%s -> %s %v", filepath.Base(filepath.Dir(f)), s.Name, Classify(s).Tier, Classify(s).Reasons)
		}
	}
}

func TestMergeFiles(t *testing.T) {
	a := "services:\n  app_proxy:\n    environment:\n      APP_PORT: 3000\n"
	b := "services:\n  app_proxy:\n    image: cfg-only\n"
	p, err := ParseFiles([][]byte{[]byte(a), []byte(b)}, nil)
	if err != nil {
		t.Fatal(err)
	}
	s := p.Services["app_proxy"]
	if s.Image != "cfg-only" || s.Environment["APP_PORT"] != "3000" {
		t.Fatalf("merge failed: %+v", s)
	}
	q, _ := Parse([]byte(a), nil)
	if !q.Services["app_proxy"].ConfigOnly {
		t.Fatal("imageless service must be ConfigOnly")
	}
}

func TestRenderMerge(t *testing.T) {
	a := "version: '3.7'\nservices:\n  s:\n    image: x:${T:-1}\n    ports: ['1:1']\n    environment: {A: '1'}\n    command: [a]\n"
	b := "services:\n  s:\n    ports: ['2:2']\n    environment: {B: '2'}\n    command: [b]\n"
	out, err := Render([][]byte{[]byte(a), []byte(b)}, nil)
	if err != nil {
		t.Fatal(err)
	}
	s := string(out)
	for _, want := range []string{"image: x:1", "\"1:1\"", "\"2:2\"", "B: \"2\"", "- b"} {
		if !strings.Contains(s, want) {
			t.Errorf("missing %q in:\n%s", want, s)
		}
	}
	if strings.Contains(s, "version") || strings.Contains(s, "- a") {
		t.Errorf("version must be dropped and command replaced:\n%s", s)
	}
}
