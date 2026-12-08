package echonetlite

// DeviceObject identifies a device object instance by its host and EOJ.
type DeviceObject struct {
	host string
	eoj  EOJ
}

func NewDeviceObject(host string, eoj EOJ) DeviceObject {
	return DeviceObject{
		host: host,
		eoj:  eoj,
	}
}

func (d DeviceObject) Host() string {
	return d.host
}

func (d DeviceObject) EOJ() EOJ {
	return d.eoj
}
