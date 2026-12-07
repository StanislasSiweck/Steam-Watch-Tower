package steam

import (
	"bytes"
	"encoding/binary"
	"net"
	"sync/atomic"
	"testing"

	"github.com/rumblefrog/go-a2s"
	"github.com/stretchr/testify/require"
)

// fakeServer is a local UDP server answering the A2S queries with prepared packets.
type fakeServer struct {
	conn net.PacketConn

	// info answers A2S_INFO; nil = no answer (timeout).
	info []byte

	// players answer A2S_PLAYER in order, the last one is repeated; empty = no answer (timeout).
	players        [][]byte
	playerRequests atomic.Int32
}

func startFakeServer(t *testing.T, info []byte, players ...[]byte) *fakeServer {
	t.Helper()
	conn, err := net.ListenPacket("udp", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.Close() })

	s := &fakeServer{conn: conn, info: info, players: players}
	go s.serve()
	return s
}

func (s *fakeServer) serve() {
	buf := make([]byte, a2s.DefaultMaxPacketSize)
	for {
		n, addr, err := s.conn.ReadFrom(buf)
		if err != nil {
			return // connection closed by the test cleanup
		}
		if n < 5 {
			continue
		}

		var reply []byte
		switch buf[4] {
		case a2s.A2S_INFO_REQUEST:
			reply = s.info
		case a2s.A2S_PLAYER_REQUEST:
			i := int(s.playerRequests.Add(1)) - 1
			if len(s.players) > 0 {
				reply = s.players[min(i, len(s.players)-1)]
			}
		}
		if reply != nil {
			_, _ = s.conn.WriteTo(reply, addr)
		}
	}
}

func (s *fakeServer) addr() (string, uint16) {
	addr := s.conn.LocalAddr().(*net.UDPAddr)
	return addr.IP.String(), uint16(addr.Port)
}

// packet builds an A2S reply: little-endian numbers and null-terminated strings.
type packet struct{ bytes.Buffer }

func newPacket(header byte) *packet {
	p := &packet{}
	p.Write([]byte{0xFF, 0xFF, 0xFF, 0xFF, header})
	return p
}

func (p *packet) str(s string) *packet {
	p.WriteString(s)
	p.WriteByte(0)
	return p
}

func (p *packet) num(v any) *packet {
	_ = binary.Write(&p.Buffer, binary.LittleEndian, v)
	return p
}

type infoPacket struct {
	name, mapName, game, version string
	players, maxPlayers, bots    uint8
	password, vac                bool
	keywords                     *string // nil = no extra data field
}

func (i infoPacket) build() []byte {
	p := newPacket(a2s.A2S_INFO_RESPONSE).
		num(uint8(17)). // protocol
		str(i.name).str(i.mapName).str("garrysmod").str(i.game).
		num(uint16(4000)). // app ID
		num(i.players).num(i.maxPlayers).num(i.bots).
		num(uint8('d')).num(uint8('l')). // dedicated, Linux
		num(i.password).num(i.vac).
		str(i.version)
	if i.keywords != nil {
		p.num(uint8(0x20)).str(*i.keywords) // EDF: keywords only
	}
	return p.Bytes()
}

type playerPacket struct {
	name     string
	score    int32
	duration float32
}

func playersReply(players ...playerPacket) []byte {
	p := newPacket(a2s.A2S_PLAYER_RESPONSE).num(uint8(len(players)))
	for i, pl := range players {
		p.num(uint8(i)).str(pl.name).num(pl.score).num(pl.duration)
	}
	return p.Bytes()
}

// challengeReply is what some servers send instead of the player list.
func challengeReply() []byte {
	return newPacket(a2s.A2S_PLAYER_CHALLENGE_REPLY_HEADER).num(int32(0x22D5A14B)).Bytes()
}
