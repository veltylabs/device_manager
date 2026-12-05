//go:build !wasm

package ui

import (
	laptop "webtyp.com/icons/laptop/buildassets"
	location "webtyp.com/icons/location/buildassets"
	network "webtyp.com/icons/network/buildassets"
	"webtyp.com/svg/sprite"
)

// Icons entrega al build los dibujos de las tres pantallas, tomados del
// conjunto compartido webtyp/icons: Equipos (laptop), Zonas (location) e
// Interfaces de red (network).
//
// Ejemplo: sprite := (&ui.Icons{}).IconSvg()
type Icons struct{}

// IconSvg devuelve los tres dibujos en un solo sprite.
//
// Ejemplo: sprite := (&ui.Icons{}).IconSvg()
func (m *Icons) IconSvg() *sprite.Sprite {
	return sprite.NewSprite(laptop.Def(), location.Def(), network.Def())
}
