package echonetlite

// Instance identifies an ECHONET Lite object by its host and EOJ.
type Instance struct {
	host string
	eoj  EOJ
}

func NewInstance(host string, eoj EOJ) Instance {
	return Instance{
		host: host,
		eoj:  eoj,
	}
}

func (i Instance) Host() string {
	return i.host
}

func (i Instance) EOJ() EOJ {
	return i.eoj
}
