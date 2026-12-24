package imapclient_test

import (
	"bufio"
	"io"
	"net"
	"strings"
	"testing"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
)

// fetchBodyStructure returns the result of a FETCH that the server answers with
// the given body structure.
func fetchBodyStructure(t *testing.T, bodyStructure string) ([]*imapclient.FetchMessageBuffer, error) {
	t.Helper()
	clientConn, serverConn := net.Pipe()
	client := imapclient.New(clientConn, nil)
	defer client.Close()
	defer serverConn.Close()

	go func() {
		io.WriteString(serverConn, "* PREAUTH ready\r\n")
		line, err := bufio.NewReader(serverConn).ReadString('\n')
		if err != nil {
			return
		}
		tag, _, _ := strings.Cut(line, " ")
		io.WriteString(serverConn, "* 1 FETCH (BODYSTRUCTURE "+bodyStructure+")\r\n"+tag+" OK done\r\n")
	}()
	return client.Fetch(imap.SeqSetNum(1), &imap.FetchOptions{
		BodyStructure: &imap.FetchItemBodyStructure{},
	}).Collect()
}

func nestedMultiparts(levels int) string {
	const text = `("text" "plain" NIL NIL NIL "7bit" 1 1)`
	return strings.Repeat("(", levels) + text + strings.Repeat(` "mixed")`, levels)
}

func TestFetch_bodyStructureDepth(t *testing.T) {
	msgs, err := fetchBodyStructure(t, nestedMultiparts(100))
	if err != nil {
		t.Fatalf("Fetch() of a nested message = %v", err)
	}
	if len(msgs) != 1 || msgs[0].BodyStructure == nil {
		t.Fatalf("Fetch() = %v, want one message with a body structure", msgs)
	}

	if _, err := fetchBodyStructure(t, nestedMultiparts(1000)); err == nil {
		t.Fatal("Fetch() of a message nested beyond the limit succeeded")
	}
}
