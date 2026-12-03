package liquidglass

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestButtonClick(t *testing.T) {
	clicks := 0
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Background(ui.RGB(40, 80, 160)).Padding(20).Children(func() {
			if Button(c, "Open").Clicked() {
				clicks++
			}
		})
	}, 260, 120)
	tt.Advance(50 * time.Millisecond)
	if err := tt.Click("Open"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(50 * time.Millisecond)
	if clicks != 1 {
		t.Fatalf("clicks = %d, want 1", clicks)
	}
	if a, ok := tt.AccessByRole(ui.RoleButton, "Open"); !ok || a.Disabled {
		t.Fatalf("button accessibility = %+v, %v", a, ok)
	}
}

func TestToggleClick(t *testing.T) {
	on := true
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Background(ui.RGB(40, 80, 160)).Padding(20).Children(func() {
			Toggle(c, &on, ToggleOptions{Label: "Wi-Fi"})
		})
	}, 200, 120)
	tt.Advance(50 * time.Millisecond)
	if err := tt.Click("Wi-Fi"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(400 * time.Millisecond)
	if on {
		t.Fatal("toggle stayed on")
	}
	a, ok := tt.AccessByRole(ui.RoleSwitch, "Wi-Fi")
	if !ok || a.Checked {
		t.Fatalf("switch accessibility = %+v, %v", a, ok)
	}
}

func TestSliderClickAndKeys(t *testing.T) {
	value := 0.5
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Background(ui.RGB(40, 80, 160)).Padding(20).Children(func() {
			Slider(c, &value, SliderOptions{Label: "Volume", Min: 0, Max: 100, Step: 1})
		})
	}, 320, 120)
	tt.Advance(50 * time.Millisecond)
	r, ok := tt.Find("Volume")
	if !ok {
		t.Fatal("slider not found")
	}
	tt.ClickAt(r.X+r.W-10, r.Y+r.H/2)
	tt.Advance(500 * time.Millisecond)
	if value < 90 {
		t.Fatalf("value after click at the end = %v, want near 100", value)
	}
	tt.Key(0, ui.KeyHome)
	tt.Advance(300 * time.Millisecond)
	if value != 0 {
		t.Fatalf("value after Home = %v, want 0", value)
	}
	tt.Key(0, ui.KeyEnd)
	tt.Advance(300 * time.Millisecond)
	if value != 100 {
		t.Fatalf("value after End = %v, want 100", value)
	}
}

func TestBottomTabsClick(t *testing.T) {
	selected := 0
	tabs := []string{"Home", "Search", "Library"}
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Background(ui.RGB(40, 80, 160)).Padding(20).Children(func() {
			BottomTabs(c, &selected, tabs, BottomTabsOptions{Label: "Sections"})
		})
	}, 400, 140)
	tt.Advance(50 * time.Millisecond)
	if err := tt.Click("Search"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(500 * time.Millisecond)
	if selected != 1 {
		t.Fatalf("selected = %d, want 1", selected)
	}
	if a, ok := tt.AccessByRole(ui.RoleTab, "Search"); !ok || !a.Selected {
		t.Fatalf("tab accessibility = %+v, %v", a, ok)
	}
}

func TestCanvasBackdrop(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Background(ui.RGB(10, 10, 10)).Padding(20).Children(func() {
			ui.Box(c).Size(160, 80).Radius(24).Material(Glass{
				Shape: CapsuleShape(),
				Backdrop: CanvasBackdrop{Draw: func(p *ui.Painter, r ui.Rect) {
					p.Fill(r, ui.RGB(240, 90, 40), 24)
				}},
				Effects: DefaultEffects(),
			})
		})
	}, 220, 120)
	tt.Frame()
	r, _, _, _ := tt.Image().At(110, 60).RGBA()
	if r>>8 < 100 {
		t.Fatalf("canvas backdrop red = %d, want the painted orange", r>>8)
	}
}

func TestEmptyBackdrop(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Background(ui.RGB(10, 10, 10)).Padding(20).Children(func() {
			ui.Box(c).Size(160, 80).Radius(24).Material(Glass{
				Shape:    CapsuleShape(),
				Backdrop: EmptyBackdrop{},
				Surface:  ui.RGB(220, 40, 60),
			})
		})
	}, 220, 120)
	tt.Frame()
	r, g, b, _ := tt.Image().At(110, 60).RGBA()
	if r>>8 < 200 || g>>8 > 80 || b>>8 > 100 {
		t.Fatalf("empty backdrop color = (%d, %d, %d), want the red surface", r>>8, g>>8, b>>8)
	}
}

func TestToggleKeyboard(t *testing.T) {
	on := false
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Background(ui.RGB(40, 80, 160)).Padding(20).Children(func() {
			Toggle(c, &on, ToggleOptions{Label: "Wi-Fi"})
		})
	}, 200, 120)
	tt.Advance(50 * time.Millisecond)
	if err := tt.Click("Wi-Fi"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(300 * time.Millisecond)
	if !on {
		t.Fatal("click did not turn the switch on")
	}
	tt.Key(0, ui.KeySpace)
	tt.Advance(300 * time.Millisecond)
	if on {
		t.Fatal("Space did not turn the switch off")
	}
}

func TestSliderDrag(t *testing.T) {
	value := 0.2
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Background(ui.RGB(40, 80, 160)).Padding(20).Children(func() {
			Slider(c, &value, SliderOptions{Label: "Volume", Min: 0, Max: 1, Width: 200})
		})
	}, 300, 120)
	tt.Advance(50 * time.Millisecond)
	r, ok := tt.Find("Volume")
	if !ok {
		t.Fatal("slider not found")
	}
	y := r.Y + r.H/2
	x := r.X + r.W*0.2
	tt.Press(x, y)
	tt.Advance(16 * time.Millisecond)
	tt.Move(x+80, y)
	tt.Advance(16 * time.Millisecond)
	tt.Release(x+80, y)
	tt.Advance(300 * time.Millisecond)
	if value < 0.4 {
		t.Fatalf("value after drag = %v, want more than 0.4", value)
	}
}

func TestBottomTabsKeyboard(t *testing.T) {
	selected := 0
	tabs := []string{"Home", "Search", "Library"}
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Background(ui.RGB(40, 80, 160)).Padding(20).Children(func() {
			BottomTabs(c, &selected, tabs, BottomTabsOptions{Label: "Sections"})
		})
	}, 400, 140)
	tt.Advance(50 * time.Millisecond)
	if err := tt.Click("Home"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(300 * time.Millisecond)
	tt.Key(0, ui.KeyRight)
	tt.Advance(300 * time.Millisecond)
	if selected != 1 {
		t.Fatalf("selected after Right = %d, want 1", selected)
	}
}
