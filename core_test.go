package main

import "testing"

func TestDemoGuide(t *testing.T) {
	d := DemoAnalysis()
	if d.TipPct != 18 || d.TipAmount != 15.48 || d.Total != 101.48 {
		t.Fatalf("demo = %+v", d)
	}
	if len(d.Chart) != 8 || len(d.Dos) == 0 || len(d.Donts) == 0 {
		t.Fatalf("chart/notes missing: %+v", d)
	}
}

func TestNoTipCultureStaysZero(t *testing.T) {
	d, err := Guide(GuideInput{Country: "JP", Situation: "restaurant", Bill: 5000, Quality: "great"})
	if err != nil || d.TipPct != 0 || d.TipAmount != 0 {
		t.Fatalf("JP = %+v err=%v", d, err)
	}
}

func TestQualityAndRounding(t *testing.T) {
	d, _ := Guide(GuideInput{Country: "FR", Situation: "cafe", Bill: 18.5, Quality: "good", Lang: "pt"})
	if d.TipPct != 7 || !d.ServiceIncluded {
		t.Fatalf("FR cafe = %+v", d)
	}
	if d.RoundedTotal < d.Total {
		t.Fatalf("rounding down: %+v", d)
	}
}

func TestInvalidInput(t *testing.T) {
	for _, in := range []GuideInput{
		{Country: "XX", Situation: "cafe", Bill: 1},
		{Country: "US", Situation: "moon", Bill: 1},
		{Country: "US", Situation: "cafe", Bill: -1},
		{Country: "US", Situation: "cafe", Bill: 1, Quality: "superb"},
	} {
		if _, err := Guide(in); err == nil {
			t.Fatalf("expected error for %+v", in)
		}
	}
}
