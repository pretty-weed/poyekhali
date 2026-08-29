package ui

import (
	pTypes "github.com/pretty-weed/poyekhali/types"
)

type UpdaterFn func(pTypes.ContextIface) error

type ModalCallback func(button int)
