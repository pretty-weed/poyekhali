package ui

import (
	"fmt"
	"testing"
)

// The function name must start with "Test" and accept *testing.T
func TestMasksScript(t *testing.T) {
	// Paste your temporary test code, function calls, or logic here
	test_masks()

}

type FlagsSlice[T Unsigned] interface {
	Int() T
}

/*type cmpMasks8 struct {
	a bitmask8
	b bitmask8
} */

type cmpMasks16 struct {
	a bitmask16
	b bitmask16
}

func TestExpectedMaskIntersections(t *testing.T) {
	for _, cm := range []cmpMasks16{
		{BodySection.Mask(), LauncherPickerSection.Mask()},
		{BodySection.Mask(), LauncherControlSection.Mask()},
		{BodySection.Mask(), VehControlSection.Mask()},
	} {
		t.Run(fmt.Sprintf("Check that %v and %v have one intersection", cm.a, cm.b), func(t *testing.T) {
			if cm.a.Int()&cm.b.Int() != 1 {
				t.Errorf("Expected one and only one intersection, found %d ([%v & %v])", cm.a.Int()&cm.b.Int(), cm.a, cm.b)
			}
		})
	}
}

func TestMasksUnique(t *testing.T) {
	sections := []SectionKey{BodySection, TabsSection, StatusSection, TitleSection}
	subsections := []SectionKey{LauncherPickerSection, LauncherControlSection, VehControlSection}
	focusZones := []FocusZone{FocusMainBody, FocusMainTabs, FocusModal, FocusMainStatus, FocusLauncherVehicleSelector, FocusLauncherVehicleControls}

	t.Run("Ensure defined flags are unique: Sections", func(t *testing.T) {
		sf := make([]interface{ Int() uint16 }, len(sections))
		for i, s := range sections {
			sf[i] = s
		}
		unique, err := FlagsUnique(0, sf...)
		if !unique {
			t.Errorf("Section keys not unique %v", err)
		}
	})

	t.Run("Ensure defined flags are unique: SubSections", func(t *testing.T) {
		sf := make([]interface{ Int() uint16 }, len(subsections))
		for i, s := range subsections {
			sf[i] = s
		}
		unique, err := FlagsUnique(255, sf...)
		if !unique {
			t.Errorf("Subsection keys not unique %v", err)
		}
	})

	t.Run("Ensure defined flags are unique: FocusZones", func(t *testing.T) {
		zi := make([]interface{ Int() uint8 }, len(focusZones))
		for i, z := range focusZones {
			zi[i] = z
		}
		unique, err := FlagsUnique(0, zi...)
		if !unique {
			t.Errorf("FocusZone keys not unique %v", err)
		}
	})

	// Checking that non-unique fails
	testDupeSK := SectionKey{TabsSection.mask}
	testDupeSSK := SectionKey{LauncherControlSection.mask}

	t.Run("Ensure identical SectionKey flags' Int() not` to zero", func(t *testing.T) {
		if testDupeSK.Int()^TabsSection.Int() != 0 {
			t.Errorf("Duplicate TabsSection did not ^ original to zero (%v ^ %v)", testDupeSK, TabsSection)
		}
	})
	t.Run("Ensure identical SubSectionKey flags' Int() not` to zero", func(t *testing.T) {
		if testDupeSSK.Int()^LauncherControlSection.Int() != 0 {
			t.Errorf("Duplicate TabsSection did not ^ original to zero (%v ^ %v)", testDupeSSK, LauncherControlSection)
		}
	})
}

func FlagsUnique[U Unsigned](maskOut U, flags ...interface{ Int() U }) (bool, error) {

	for i, v := range flags {
		for j, w := range flags {
			if i == j {
				continue
			}
			if (v.Int()&^maskOut)&w.Int() != 0 {
				return false, fmt.Errorf("Intersection between %v and %v (%v)", v, w, v.Int()&w.Int())
			}
		}
	}
	return true, nil
}
