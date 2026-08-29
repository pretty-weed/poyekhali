package ui

import "github.com/metaspartan/gotui/v5/widgets"

type Pickr struct {
	*widgets.TabPane
}

func (p *Pickr) SetItems(items ...string) {
	p.TabNames = items
}
