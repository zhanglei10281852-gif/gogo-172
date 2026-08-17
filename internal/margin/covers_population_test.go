package margin

import (
	"strings"
	"testing"

	"rimweight/internal/frame"
)

const population = `# count: n
region   sex      n
north    female   30
north    male     20
south    female   25
south    male     25
`

func populationFrame(t *testing.T) *frame.Frame {
	t.Helper()
	f, err := frame.ParseString("population.dat", population)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	return f
}

// TestMarginsMustCoverTheWholePopulation covers the one thing about a set of
// margins that cannot be recovered from later. A margin is a share of the
// population, so its shares add up to the population. Shares that add up to nine
// tenths describe a population nine tenths the size, and a sample raked to them
// pulls against every other margin for ever: the run never settles, and the
// figures it would produce are shares of a base that no longer means anything.
// Nothing downstream can tell that apart from a sample that simply will not rake,
// so it has to be refused here, against the file and the line it came from.
func TestMarginsMustCoverTheWholePopulation(t *testing.T) {
	f := populationFrame(t)

	short, err := ParseString("worksheet.margins", "region north 0.5\nregion south 0.4\n")
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	err = short.Validate(f)
	if err == nil {
		t.Fatalf("shares adding up to nine tenths were accepted")
	}
	for _, want := range []string{
		"worksheet.margins", "region", "0.900000", "not 1", "whole population",
	} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("%v, want it to mention %q", err, want)
		}
	}

	long, err := ParseString("worksheet.margins", "region north 0.7\nregion south 0.4\n")
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if err := long.Validate(f); err == nil ||
		!strings.Contains(err.Error(), "1.100000") {
		t.Fatalf("shares adding up to eleven tenths gave %v", err)
	}

	// A set that covers the population is accepted, and so is one only a
	// rounding error away from it.
	for _, text := range []string{
		"region north 0.6\nregion south 0.4\n",
		"region north 0.6000004\nregion south 0.3999996\n",
		"region north 0.3333333\nregion south 0.6666667\n",
	} {
		set, err := ParseString("good.margins", text)
		if err != nil {
			t.Fatalf("Parse: %v", err)
		}
		if err := set.Validate(f); err != nil {
			t.Fatalf("%q was refused: %v", text, err)
		}
	}

	// A tenth of a percentage point out is not a rounding error, and is refused.
	for _, text := range []string{
		"region north 0.6\nregion south 0.399\n",
		"region north 0.6\nregion south 0.4004\n",
		"region north 0.5\nregion south 0.5001\n",
	} {
		set, err := ParseString("near.margins", text)
		if err != nil {
			t.Fatalf("Parse: %v", err)
		}
		if err := set.Validate(f); err == nil {
			t.Fatalf("%q was accepted", text)
		}
	}

	// When one variable in a file is short, that variable is the one named, and
	// the sound ones are not blamed for it.
	mixed, err := ParseString("mixed.margins",
		"region north 0.6\nregion south 0.4\nsex female 0.45\nsex male 0.45\n")
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	err = mixed.Validate(f)
	if err == nil {
		t.Fatalf("a file with one short margin was accepted")
	}
	if !strings.Contains(err.Error(), "the shares for sex add up to 0.900000") {
		t.Fatalf("%v, want the complaint to name sex", err)
	}
	if strings.Contains(err.Error(), "for region") {
		t.Fatalf("%v, want region left out of it", err)
	}

	// The refusal happens whatever else is right about the file: the levels can
	// all be there, all be positive, and cover the data exactly.
	set, err := ParseString("tidy.margins", "region north 0.45\nregion south 0.45\n")
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	region := set.Of("region")
	for _, level := range region.Levels() {
		if f.LevelIndex("region", level) < 0 {
			t.Fatalf("%s is not a level of the data", level)
		}
		if share, ok := region.Share(level); !ok || share <= 0 {
			t.Fatalf("%s has share %g ok=%v", level, share, ok)
		}
	}
	if len(region.Levels()) != f.LevelCount("region") {
		t.Fatalf("the margin covers %d of %d levels", len(region.Levels()), f.LevelCount("region"))
	}
	if err := set.Validate(f); err == nil {
		t.Fatalf("a tidy set of shares adding up to nine tenths was accepted")
	}
}
