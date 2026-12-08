package echonetlite

import (
	"context"
	"fmt"
	"log/slog"
	"net"
)

type Node struct {
	Host        string
	NodeProfile NodeProfile
}

type NodeScanner struct {
	conn *Connection
}

func NewNodeScanner(conn *Connection) NodeScanner {
	return NodeScanner{conn: conn}
}

func (s NodeScanner) Scan(ctx context.Context) ([]Node, error) {
	nodeProfileInstanceEOJ := EOJ{0x0E, 0xF0, 0x01}
	req := newGetRequest(nodeProfileInstanceEOJ, []uint8{0x80, 0xD6})
	responses, err := s.conn.Multicast(ctx, req)
	if err != nil {
		return nil, err
	}

	var nodes []Node
	for _, res := range responses {
		nodeProfile, err := decodeNodeProfile(req, res.Frame)
		if err != nil {
			slog.Warn("ignoring invalid node profile response", "addr", res.Addr.String(), "err", err)
			continue
		}
		host, _, err := net.SplitHostPort(res.Addr.String())
		if err != nil {
			host = res.Addr.String()
		}
		nodes = append(nodes, Node{Host: host, NodeProfile: nodeProfile})
	}
	return nodes, nil
}

func decodeNodeProfile(req Frame, res *Frame) (NodeProfile, error) {
	edtByEPC, err := getResponseEDTByEPC(req, res)
	if err != nil {
		return NodeProfile{}, err
	}
	status, err := decodeByte(edtByEPC[0x80], 0x30, 0x31)
	if err != nil {
		return NodeProfile{}, fmt.Errorf("operating status (EPC 0x80): %w", err)
	}
	selfNodeInstanceListSEDT := edtByEPC[0xD6]
	if len(selfNodeInstanceListSEDT) == 0 || len(selfNodeInstanceListSEDT) != 1+3*int(selfNodeInstanceListSEDT[0]) {
		return NodeProfile{}, fmt.Errorf("invalid Self-node instance list S length (EPC 0xD6)")
	}
	nodeProfile := NodeProfile{OperatingStatus: status == 0x30}
	for i := 1; i < len(selfNodeInstanceListSEDT); i += 3 {
		nodeProfile.SelfNodeInstanceListS = append(nodeProfile.SelfNodeInstanceListS, EOJ(selfNodeInstanceListSEDT[i:i+3]))
	}
	return nodeProfile, nil
}
