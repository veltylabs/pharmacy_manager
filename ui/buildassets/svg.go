package buildassets

import (
	"github.com/veltylabs/pharmacy_manager/ui"
	"webtyp.com/svg/sprite"
)

// boxPath es el dibujo del icono que comparten los tres: una caja.
const boxPath = "M2 4l6-3 6 3v8l-6 3-6-3V4zm6-1.7L4.2 4.2 8 6.1l3.8-1.9L8 2.3zM3 5.4v6l4.5 2.2V7.6L3 5.4zm10 0L8.5 7.6v6L13 11.4v-6z"

// IconSvg lo ejecuta sitec al construir: nada de esto llega al navegador.
func IconSvg() *sprite.Sprite {
	return sprite.NewSprite(
		sprite.Define(ui.IconPharmacy, "0 0 16 16", sprite.Path(boxPath)),
		sprite.Define(ui.IconProducts, "0 0 16 16", sprite.Path(boxPath)),
		sprite.Define(ui.IconLocations, "0 0 16 16", sprite.Path(boxPath)),
	)
}
