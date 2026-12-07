package echonetlite

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"time"
)

const (
	esvGet    = 0x62
	esvGetRes = 0x72
	esvGetSNA = 0x52
)

var controllerEOJ = EOJ{0x05, 0xFF, 0x01}

type propertyReader struct {
	conn        *Connection
	host        string
	eoj         EOJ
	minimumWait time.Duration
}

func (r propertyReader) warnInvalidOptionalProperty(ctx context.Context, epc uint8, err error) {
	slog.WarnContext(ctx, "ignoring invalid optional property",
		"host", r.host, "eoj", r.eoj.String(), "epc", fmt.Sprintf("0x%02X", epc), "err", err)
}

// propertyDecodeError returns errors for required EPCs and logs errors for optional EPCs.
func (r propertyReader) propertyDecodeError(ctx context.Context, epc uint8, err error, required []uint8) error {
	if slices.Contains(required, epc) {
		return fmt.Errorf("EPC 0x%02X: %w", epc, err)
	}
	r.warnInvalidOptionalProperty(ctx, epc, err)
	return nil
}

func (r propertyReader) required(ctx context.Context, epcs ...uint8) (map[uint8][]byte, error) {
	return r.group(ctx, epcs, nil)
}

// group enforces the caller's required EPCs. The Get property map can select
// additional EPCs whose values may be absent in a Get_SNA response.
func (r propertyReader) group(ctx context.Context, required, optional []uint8) (map[uint8][]byte, error) {
	edtByEPC, err := r.get(ctx, slices.Concat(required, optional))
	if err != nil {
		return nil, err
	}
	for _, epc := range required {
		if len(edtByEPC[epc]) == 0 {
			return nil, fmt.Errorf("missing required EPC 0x%02X", epc)
		}
	}
	return edtByEPC, nil
}

// optionalIndividually reads the optional EPCs selected by the caller, one per request.
// Get_SNA without an EDT leaves that property absent.
func (r propertyReader) optionalIndividually(ctx context.Context, epcs []uint8) (map[uint8][]byte, error) {
	edtByEPC := make(map[uint8][]byte, len(epcs))
	for _, epc := range epcs {
		reply, err := r.get(ctx, []uint8{epc})
		if err != nil {
			return nil, fmt.Errorf("read EPC 0x%02X: %w", epc, err)
		}
		edtByEPC[epc] = reply[epc]
	}
	return edtByEPC, nil
}

func (r propertyReader) get(ctx context.Context, epcs []uint8) (map[uint8][]byte, error) {
	req := newGetRequest(r.eoj, epcs)
	res, err := r.conn.unicast(ctx, r.host, req, r.minimumWait)
	if err != nil {
		return nil, err
	}
	return getResponseEDTByEPC(req, res)
}

func newGetRequest(eoj EOJ, epcs []uint8) Frame {
	req := Frame{SEOJ: controllerEOJ, DEOJ: eoj, ESV: esvGet}
	for _, epc := range epcs {
		req.Properties = append(req.Properties, Property{EPC: epc})
	}
	return req
}

func getResponseEDTByEPC(req Frame, res *Frame) (map[uint8][]byte, error) {
	if res.SEOJ != req.DEOJ || res.DEOJ != req.SEOJ || (res.ESV != esvGetRes && res.ESV != esvGetSNA) {
		return nil, fmt.Errorf("unexpected Get response from %s to %s with ESV 0x%02X", res.SEOJ, res.DEOJ, res.ESV)
	}

	edtByEPC := make(map[uint8][]byte, len(res.Properties))
	shortSNA := res.ESV == esvGetSNA && len(res.Properties) < len(req.Properties)
	unavailable := shortSNA
	for i, property := range res.Properties {
		if !slices.ContainsFunc(req.Properties, func(request Property) bool { return request.EPC == property.EPC }) {
			return nil, fmt.Errorf("unexpected EPC 0x%02X", property.EPC)
		}
		if _, exists := edtByEPC[property.EPC]; exists {
			return nil, fmt.Errorf("duplicate EPC 0x%02X", property.EPC)
		}
		// §4.2.3.3 permits a prefix when a Get_SNA cannot fit or process the full response.
		if shortSNA && property.EPC != req.Properties[i].EPC {
			return nil, fmt.Errorf("EPC 0x%02X out of order in short Get_SNA", property.EPC)
		}
		if len(property.EDT) == 0 {
			if res.ESV == esvGetRes {
				return nil, fmt.Errorf("empty Get_Res EDT for EPC 0x%02X", property.EPC)
			}
			unavailable = true
		}
		edtByEPC[property.EPC] = property.EDT
	}
	if res.ESV == esvGetRes && len(edtByEPC) != len(req.Properties) {
		return nil, fmt.Errorf("unexpected property count: got %d, want %d", len(edtByEPC), len(req.Properties))
	}
	if res.ESV == esvGetSNA && !unavailable {
		return nil, fmt.Errorf("Get_SNA response contains all requested values")
	}
	return edtByEPC, nil
}
