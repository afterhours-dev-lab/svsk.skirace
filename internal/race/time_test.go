package race

import "testing"

func TestParseTime(t *testing.T) {
	valid := map[string]Time{
		"1:12,34": 7234, "1:12.34": 7234, "11234": 7234, " 11234 ": 7234,
		"72,34": 7234, "7234": 7234, "59,9": 5990, "1:05": 6500,
		"105,5": 10550, "905": 905, "100000": 60000,
	}
	for in, want := range valid {
		if got, err := ParseTime(in); err != nil || got != want {
			t.Errorf("ParseTime(%q) = %d, %v; want %d", in, got, err, want)
		}
	}
	for _, in := range []string{"", "72", "0", "000", "1:72,00", "17234", "abc", "-1:12,34", "1:12,345", "1234567"} {
		if got, err := ParseTime(in); err == nil {
			t.Errorf("ParseTime(%q) = %d, want an error", in, got)
		}
	}
}

func TestTimeString(t *testing.T) {
	for in, want := range map[Time]string{7234: "1:12,34", 905: "0:09,05", 60000: "10:00,00", -5: "-0:00,05"} {
		if got := in.String(); got != want {
			t.Errorf("Time(%d) = %q, want %q", in, got, want)
		}
	}
}
