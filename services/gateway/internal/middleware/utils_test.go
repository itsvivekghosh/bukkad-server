package middleware

import (
	"testing"
)

func TestIsHopByHopHeader(t *testing.T) {
	if !isHopByHopHeader("Connection") {
		t.Fatal("expected Connection to be hop-by-hop")
	}
	if !isHopByHopHeader("Keep-Alive") {
		t.Fatal("expected Keep-Alive to be hop-by-hop")
	}
	if !isHopByHopHeader("Proxy-Authenticate") {
		t.Fatal("expected Proxy-Authenticate to be hop-by-hop")
	}
	if !isHopByHopHeader("Proxy-Authorization") {
		t.Fatal("expected Proxy-Authorization to be hop-by-hop")
	}
	if !isHopByHopHeader("TE") {
		t.Fatal("expected TE to be hop-by-hop")
	}
	if !isHopByHopHeader("Trailers") {
		t.Fatal("expected Trailers to be hop-by-hop")
	}
	if !isHopByHopHeader("Transfer-Encoding") {
		t.Fatal("expected Transfer-Encoding to be hop-by-hop")
	}
	if !isHopByHopHeader("Upgrade") {
		t.Fatal("expected Upgrade to be hop-by-hop")
	}

	if isHopByHopHeader("Content-Type") {
		t.Fatal("expected Content-Type not to be hop-by-hop")
	}
	if isHopByHopHeader("Authorization") {
		t.Fatal("expected Authorization not to be hop-by-hop")
	}
	if isHopByHopHeader("Host") {
		t.Fatal("expected Host not to be hop-by-hop")
	}
	if isHopByHopHeader("") {
		t.Fatal("expected empty string not to be hop-by-hop")
	}
}
