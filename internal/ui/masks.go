package ui

import (
	"fmt"
	"slices"
)

var Masks []uint32

func init() {
	Masks = make([]uint32, 32)
	for i := range 32 {
		v := uint32(1 << i)
		Masks[i] = v
	}
}

type Unsigned interface {
	~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr
}

type bitmask8 uint8
type bitmask16 uint16
type bitmask32 uint32
type bitmask64 uint64

func (b bitmask8) Int() uint8 {
	return uint8(b)
}
func (b bitmask8) String() string {
	bits := make([]bool, 8)
	inty := b.Int()
	for i := range 8 {
		bits[i] = uint8(Masks[i])&inty != 0
	}
	bp := make([]any, len(bits))
	for i, bv := range bits {
		if bv {
			bp[len(bits)-1-i] = 1
		} else {
			bp[len(bits)-1-i] = 0
		}
	}
	slices.Reverse(bp)
	return fmt.Sprintf("%d%d%d%d%d%d%d%d", bp...,
	)
}

func (b bitmask16) Int() uint16 {
	return uint16(b)
}

func (b bitmask16) String() string {
	bits := make([]bool, 16)
	inty := b.Int()
	for i := range 16 {
		bits[i] = uint16(Masks[i])&inty != 0
	}
	bp := make([]any, len(bits))
	for i, bv := range bits {
		if bv {
			bp[i] = 1
		} else {
			bp[i] = 0
		}
	}
	slices.Reverse(bp)
	//bp = append([]any{bp}, bp)
	//return fmt.Sprint(bp)
	return fmt.Sprintf("%d%d%d%d%d%d%d%d%d%d%d%d%d%d%d%d", bp...)
}

func (b bitmask32) Int() uint32 {
	return uint32(b)
}

func (b bitmask64) Int() uint64 {
	return uint64(b)
}

type FocusZoneMask bitmask8

func (m FocusZoneMask) String() string {
	return FocusZone{m}.String()
}

func (m FocusZoneMask) Int() uint8 {
	return uint8(m)
}

type SectionKeyMask bitmask16

func (m SectionKeyMask) Int() uint16 {
	return uint16(m)
}

func (m SectionKeyMask) String() string {
	return bitmask16(m).String()
}

const (
	// Section keys
	bodySection SectionKeyMask = 1 << iota
	tabsSection
	statusSection
	titleSection
)
const (
	// Subsections
	//Launcher Sections
	launcherPickerSection = 256<<iota | bodySection
	launcherControlSection

	// CnC Sections
	vehControlSection
)
const (
	// FocusZones
	focusMainBody FocusZoneMask = 1 << iota
	focusMainTabs
	focusModal
	focusMainStatus

	//Launcher FocusZones
	focusLauncherVehicleSelector
	focusLauncherVehicleInfo
	focusLauncherVehicleControls
)

func init() {
	fmt.Println("constants", bodySection, tabsSection, statusSection, launcherPickerSection, launcherControlSection)
}

type BaseBitmaskIface[U Unsigned] interface {
	Int() U
	String() string
}

type BaseBitmask[U Unsigned] interface {
	bitmask8 | bitmask16 | bitmask32 | bitmask64
	Unsigned
	BaseBitmaskIface[U]
}

type BitmaskMethIface[U Unsigned, B BaseBitmask[U]] interface {
	String() string
	Mask() B
	Int() U
}

type SpecificBitmask[U Unsigned] interface {
	SectionKeyMask | FocusZoneMask
	BaseBitmaskIface[U]
}

type Flags[M SpecificBitmask[U], U Unsigned, B BaseBitmask[U]] struct {
	mask M
}

func (f Flags[M, U, B]) String() string {

	return B(f.mask).String()
}

func (f Flags[M, U, B]) Int() U {
	return U(f.mask)
}

func (f Flags[M, U, B]) Mask() B {
	return B(f.Int())
}

type SectionKey = Flags[SectionKeyMask, uint16, bitmask16]

func NewSectionKey(m SectionKeyMask) SectionKey {
	return SectionKey{m}
}

type FocusZone = Flags[FocusZoneMask, uint8, bitmask8]

func NewFocusZone(m FocusZoneMask) FocusZone {
	return FocusZone{m}
}

var BodySection, TabsSection, StatusSection, TitleSection, LauncherPickerSection, LauncherControlSection, VehControlSection SectionKey
var NoFocus, FocusMainBody, FocusMainTabs, FocusModal, FocusMainStatus, FocusLauncherVehicleSelector, FocusLauncherVehicleControls FocusZone

func init() {
	BodySection = NewSectionKey(bodySection)
	TabsSection = NewSectionKey(tabsSection)
	StatusSection = NewSectionKey(statusSection)
	TitleSection = NewSectionKey(titleSection)
	LauncherPickerSection = NewSectionKey(launcherPickerSection)
	LauncherControlSection = NewSectionKey(launcherControlSection)
	VehControlSection = NewSectionKey(vehControlSection)

	NoFocus = NewFocusZone(FocusZoneMask(uint8(0)))
	FocusMainBody = NewFocusZone(focusMainBody)
	FocusMainTabs = NewFocusZone(focusMainTabs)
	FocusModal = NewFocusZone(focusModal)
	FocusMainStatus = NewFocusZone(focusMainStatus)
	FocusLauncherVehicleSelector = NewFocusZone(focusLauncherVehicleSelector)
	FocusLauncherVehicleControls = NewFocusZone(focusLauncherVehicleControls)
}

func test_masks() {
	fmt.Println("Sec consts")
	for _, sec := range []BitmaskMethIface[uint16, bitmask16]{
		BodySection,
		TabsSection,
		StatusSection,
		TitleSection,
	} {
		fmt.Println("sc", sec.Int(), sec.String(), sec.Int()&BodySection.Int(), sec.Int()&TabsSection.Int(), sec.Int()&StatusSection.Int(), sec.Int()&TitleSection.Int())
	}
	fmt.Println("SubSec Consts")
	fmt.Println("val, mask, &body, &Tabs, &Status, &Title")
	for _, sec := range []SectionKeyMask{launcherPickerSection, launcherControlSection, vehControlSection} {
		fmt.Println("ssc", sec.Int(), sec.String(), sec&BodySection.mask, sec&TabsSection.mask, sec&StatusSection.mask, sec&TitleSection.mask)
	}
	fmt.Println("Focus consts")
	fmt.Println(
		"body:", FocusMainBody, "tabs", FocusMainTabs, "modal", FocusModal,
	)

	fmt.Println(
		//Launcher Sections
		LauncherPickerSection,
		LauncherControlSection,
	)

	fmt.Println(
		// CnC Sections
		VehControlSection,
	)
	for c := range []interface{}{BodySection, TabsSection, StatusSection, TitleSection, LauncherPickerSection, LauncherControlSection} {
		fmt.Printf("%v %d\n", c, c)

	}
}
