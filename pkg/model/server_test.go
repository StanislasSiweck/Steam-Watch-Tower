package model

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestServer_Address(t *testing.T) {
	tests := []struct {
		name string
		host string
		port uint16
		want string
	}{
		{"ipv4", "127.0.0.1", 27015, "127.0.0.1:27015"},
		{"hostname", "gmod.example.com", 27016, "gmod.example.com:27016"},
		{"ipv6 is bracketed", "::1", 27015, "[::1]:27015"},
		{"max port", "10.0.0.1", 65535, "10.0.0.1:65535"},
		{"zero port", "10.0.0.1", 0, "10.0.0.1:0"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := Server{Host: tt.host, Port: tt.port}

			assert.Equal(t, tt.want, s.Address())
		})
	}
}
