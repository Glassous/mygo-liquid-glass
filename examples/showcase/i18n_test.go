package main

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestLanguageSwitch(t *testing.T) {
	a := newApp()
	tt := ui.NewTester(a.view, 1240, 820)

	if !tt.HasText("Liquid Glass Lab") {
		t.Fatal("English title is missing from the first frame")
	}
	if err := tt.Click("简体中文"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("液态玻璃实验室") {
		t.Fatalf("Chinese title is missing after switching; texts: %v", tt.Texts())
	}
	if !tt.HasText("玻璃控制") {
		t.Fatal("Chinese controls are missing after switching")
	}
	if err := tt.Click("English"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Liquid Glass Lab") {
		t.Fatalf("English title is missing after switching back; texts: %v", tt.Texts())
	}
}
