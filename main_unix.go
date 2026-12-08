//go:build linux || darwin

package main

import (
	"encoding/json"
	"fmt"
	"os"
)

// Stateless bridge: the desktop frontend never implements the HEX encoding.
type request struct {
	Action   string
	Raw      []byte
	Label    string
	Slot     int
	Template int
	TP       TP
	Draft    *Draft
}
type response struct {
	Raw     []byte `json:"raw,omitempty"`
	Draft   *Draft `json:"draft,omitempty"`
	Label   string `json:"label"`
	Slots   []TP   `json:"slots,omitempty"`
	Error   string `json:"error,omitempty"`
	Version string `json:"version"`
}

func process(r request) (response, error) {
	out := response{Version: version}
	var a Image
	var d Draft
	var e error
	draftMode := r.Draft != nil
	if r.Action == "blank" {
		d = blankDraft()
		draftMode = true
	} else if draftMode {
		d = *r.Draft
		if e = d.validate(); e != nil {
			return out, e
		}
	} else {
		a, e = parse(r.Raw)
		if e != nil {
			if d, e = parseDraft(r.Raw); e != nil {
				return out, fmt.Errorf("invalid HEX or draft: %w", e)
			}
			draftMode = true
		} else if gen, ok := generatedDraft(a); ok {
			d = gen
			draftMode = true
		}
	}
	if r.Label != "" {
		if !validName(r.Label) {
			return out, fmt.Errorf("label: 1–16 printable ASCII characters")
		}
		if draftMode {
			d.Label = r.Label
		} else if e = a.setLabel(r.Label); e != nil {
			return out, e
		}
	}
	switch r.Action {
	case "blank", "open", "label":
	case "profile":
		if draftMode {
			d, e = draftCatalog(d)
		} else {
			a, e = applyCatalog(a)
		}
	case "edit":
		if r.Slot < 0 || r.Slot >= 32 {
			return out, fmt.Errorf("invalid slot")
		}
		if draftMode {
			e = d.edit(r.Slot, r.TP)
		} else {
			e = a.edit(r.Slot, r.TP)
		}
	case "clear":
		if r.Slot < 0 || r.Slot >= 32 {
			return out, fmt.Errorf("invalid slot")
		}
		if draftMode {
			e = d.edit(r.Slot, TP{})
		} else {
			e = a.clearSlot(r.Slot)
		}
	case "clone":
		if r.Slot < 0 || r.Slot >= 32 || r.Template < 0 || r.Template >= 32 {
			return out, fmt.Errorf("invalid slot")
		}
		if draftMode {
			if !d.tp(r.Slot).Empty || d.tp(r.Template).Empty {
				return out, fmt.Errorf("empty destination and occupied template required")
			}
			e = d.edit(r.Slot, d.tp(r.Template))
		} else {
			e = a.cloneSlot(r.Slot, r.Template)
		}
	case "export", "program":
		if draftMode {
			a, e = generateHEX(d)
		}
		if e == nil && r.Action == "program" {
			e = programmableImage(a)
		}
		if e != nil {
			return out, e
		}
		out.Raw = a.data()
		out.Label = a.label()
		return out, nil
	default:
		return out, fmt.Errorf("unknown action")
	}
	if e != nil {
		return out, e
	}
	out.Slots = make([]TP, 32)
	if draftMode {
		out.Draft = &d
		out.Label = d.Label
		for i := range out.Slots {
			out.Slots[i] = d.tp(i)
		}
	} else {
		out.Raw = a.data()
		out.Label = a.label()
		for i := range out.Slots {
			out.Slots[i] = a.tp(i)
		}
	}
	return out, nil
}
func main() {
	var r request
	out := response{Version: version}
	if e := json.NewDecoder(os.Stdin).Decode(&r); e != nil {
		out.Error = e.Error()
	} else {
		v, e := process(r)
		out = v
		if e != nil {
			out.Error = e.Error()
		}
	}
	_ = json.NewEncoder(os.Stdout).Encode(out)
}
