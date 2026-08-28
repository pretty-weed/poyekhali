package poyekhali_types

import (
	"errors"

	"github.com/atburke/krpc-go/spacecenter"
)

var SC spacecenter.SpaceCenter

func init() {
	SC = spacecenter.SpaceCenter{}
}

type SpaceCenterWrapper struct {
	*spacecenter.SpaceCenter
}

func (w SpaceCenterWrapper) Validate() error {
	if w.SpaceCenter == nil {
		return errors.New("SpaceCenter is nil")
	}
	if w.SpaceCenter.Client == nil {
		return errors.New("SpaceCenter Client is Nil")
	}

	return nil
}

func (w SpaceCenterWrapper) Client() ClientInterface {
	if w.SpaceCenter == nil {
		return ClientInterface(nil)
	}
	return w.SpaceCenter.Client
}
