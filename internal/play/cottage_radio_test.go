package play

import (
	"image"
	"testing"

	cottage "ebe-boilerplate/cozy-cottage"
)

func TestResumeFormerRadioPopup(t *testing.T) {
	c := NewCollection()
	c.New(CottageID, 0, 1)
	s := &c.Cottage
	s.Scene = cottage.LegacyRadioControls
	s.Radio = true
	s.Placement[cottage.RadioItem] = image.Pt(59, 80)
	data, err := c.Encode()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	s.Scene = cottage.Home
	if restored.Cottage != *s {
		t.Fatal(restored.Cottage)
	}
}
