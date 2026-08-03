package nbmecalc

import "testing"

func TestConvert(t *testing.T) {
	form30 := 30
	cases := []struct {
		source Source
		score  float64
		want   int
	}{
		{NBME, 240, 248},
		{UWSA1, 250, 251},
		{UWSA2, 250, 253},
		{Free120, 75, 248},
		{AMBOSS, 75, 243},
		{CMS, 75, 248},
	}
	for _, tc := range cases {
		got, err := Convert(tc.source, tc.score, Step2, &form30)
		if err != nil || got != tc.want {
			t.Fatalf("Convert(%s, %v) = %v, %v; want %v", tc.source, tc.score, got, err, tc.want)
		}
	}
}

func TestRejectsInvalid(t *testing.T) {
	if _, err := Convert(Source("OTHER"), 240, Step2, nil); err == nil {
		t.Fatal("expected unsupported source error")
	}
}
