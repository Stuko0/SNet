package icons

import (
	nf "github.com/lrstanley/go-nf"
	"github.com/lrstanley/go-nf/glyphs/fa"
)

var (
	IconLogo    = fa.Gear
	IconStatus  = fa.Terminal
	IconWifi    = fa.Signal
	IconSaved   = fa.Database
	IconVPN     = fa.Shield
	IconHotspot = fa.Bolt
	IconKey     = fa.Key
	IconPlug    = fa.Plug
	IconLink    = fa.Link
	IconWrench  = fa.ScrewdriverWrench
	IconNetwork = fa.NetworkWired
	IconCheck   = fa.Check
	IconClose   = fa.Close
	IconEdit    = fa.Pencil
	IconStar    = fa.Star
	IconTrash   = fa.Trash
)

func String(g nf.Glyph) string {
	return g.String()
}
