package service

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/bhukkad/platform-go/v2/database"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"
)

// This file implements a tiny in-process PostgreSQL wire-protocol server. It
// speaks just enough of the v3 protocol (startup, auth, simple query) to let
// pgx connect and run queries. Every SELECT returns an empty result set and
// every INSERT/UPDATE/DELETE reports success. COUNT(*) and EXISTS probes return
// a single row so the repository success branches can be exercised without a
// real database or a mocking library.

const (
	sslRequestCode  = 80877103
	gssEncReqCode   = 80877104
	protocolVersion = 196608
)

type fakePG struct {
	ln net.Listener

	mu         sync.Mutex
	countValue int64
	exists     bool
	selectRows bool
	seeded     map[string][]fakeRow
}

// fakeRow is a single result row: column values in text format plus their OIDs.
// A value equal to nullValue encodes SQL NULL.
type fakeRow struct {
	values []string
	oids   []uint32
}

const nullValue = "\x00NULL"

const (
	oidBool        uint32 = 16
	oidInt8        uint32 = 20
	oidInt4        uint32 = 23
	oidText        uint32 = 25
	oidTextArray   uint32 = 1009
	oidUUID        uint32 = 2950
	oidTimestamptz uint32 = 1184
)

func (f *fakePG) seed(sub string, rows ...fakeRow) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.seeded[strings.ToUpper(sub)] = rows
}

func startFakePG(t *testing.T) *fakePG {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	f := &fakePG{ln: ln, seeded: make(map[string][]fakeRow)}
	t.Cleanup(func() { _ = ln.Close() })
	go f.acceptLoop()
	return f
}

func (f *fakePG) addr() string { return f.ln.Addr().String() }

func (f *fakePG) setCount(v int64) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.countValue = v
}

func (f *fakePG) setExists(v bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.exists = v
}

func (f *fakePG) setSelectRows(v bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.selectRows = v
}

func (f *fakePG) acceptLoop() {
	for {
		conn, err := f.ln.Accept()
		if err != nil {
			return
		}
		go f.handle(conn)
	}
}

func (f *fakePG) handle(conn net.Conn) {
	defer func() {
		_ = conn.Close()
		// A malformed exchange should not crash the test binary.
		_ = recover()
	}()
	_ = conn.SetDeadline(time.Now().Add(30 * time.Second))

	if !f.handshake(conn) {
		return
	}
	for {
		typ, body, err := readMessage(conn)
		if err != nil {
			return
		}
		switch typ {
		case 'Q':
			query := strings.TrimRight(string(body), "\x00")
			f.handleQuery(conn, query)
		case 'X': // Terminate
			return
		case 'S': // Sync
			writeReady(conn)
		default:
			// Ignore anything else (e.g. Flush).
		}
	}
}

func (f *fakePG) handshake(conn net.Conn) bool {
	// The first message may be an SSL/GSS encryption request; reply "no".
	for {
		lenBuf, err := readN(conn, 4)
		if err != nil {
			return false
		}
		length := int(binary.BigEndian.Uint32(lenBuf))
		body, err := readN(conn, length-4)
		if err != nil {
			return false
		}
		if len(body) < 4 {
			return false
		}
		code := binary.BigEndian.Uint32(body[:4])
		if code == sslRequestCode || code == gssEncReqCode {
			if _, err := conn.Write([]byte{'N'}); err != nil {
				return false
			}
			continue
		}
		// Otherwise this is the StartupMessage; proceed with authentication.
		break
	}

	// AuthenticationOk
	writeMsgSized(conn, 'R', 4, func(b []byte) {
		binary.BigEndian.PutUint32(b, 0)
	})
	writeParameterStatus(conn, "server_version", "16.0")
	writeParameterStatus(conn, "server_encoding", "UTF8")
	writeParameterStatus(conn, "client_encoding", "UTF8")
	writeParameterStatus(conn, "DateStyle", "ISO, MDY")
	writeParameterStatus(conn, "TimeZone", "UTC")
	writeParameterStatus(conn, "integer_datetimes", "on")
	writeParameterStatus(conn, "standard_conforming_strings", "on")

	// BackendKeyData
	writeMsgSized(conn, 'K', 8, func(b []byte) {
		binary.BigEndian.PutUint32(b[0:], 1234)
		binary.BigEndian.PutUint32(b[4:], 5678)
	})
	writeReady(conn)
	return true
}

func (f *fakePG) handleQuery(conn net.Conn, query string) {
	q := strings.TrimSpace(query)
	up := strings.ToUpper(q)

	if q == "" || q == ";" {
		// EmptyQueryResponse
		writeMsgSized(conn, 'I', 0, nil)
		writeReady(conn)
		return
	}

	if strings.HasPrefix(up, "SELECT COUNT(*)") {
		f.mu.Lock()
		count := f.countValue
		f.mu.Unlock()
		writeRowDescriptionTyped(conn, "count", oidInt8, 8)
		writeDataRow(conn, []string{strconv.FormatInt(count, 10)})
		writeCommandComplete(conn, "SELECT 1")
		writeReady(conn)
		return
	}

	if strings.HasPrefix(up, "SELECT EXISTS(") {
		f.mu.Lock()
		exists := f.exists
		f.mu.Unlock()
		value := "f"
		if exists {
			value = "t"
		}
		writeRowDescriptionTyped(conn, "exists", oidBool, 1)
		writeDataRow(conn, []string{value})
		writeCommandComplete(conn, "SELECT 1")
		writeReady(conn)
		return
	}

	f.mu.Lock()
	var seeded []fakeRow
	matched := false
	for key, rows := range f.seeded {
		if strings.Contains(up, key) {
			seeded = rows
			matched = true
			break
		}
	}
	selectRows := f.selectRows
	f.mu.Unlock()

	if matched {
		writeRowDescriptionOIDs(conn, seeded[0].oids)
		for _, row := range seeded {
			writeDataRow(conn, row.values)
		}
		writeCommandComplete(conn, "SELECT "+strconv.Itoa(len(seeded)))
		writeReady(conn)
		return
	}

	switch {
	case strings.HasPrefix(up, "SELECT"),
		strings.HasPrefix(up, "WITH"),
		strings.HasPrefix(up, "SHOW"),
		strings.HasPrefix(up, "VALUES"),
		strings.HasPrefix(up, "TABLE"),
		strings.Contains(up, "RETURNING"):
		writeRowDescription(conn)
		if selectRows {
			// One column cannot satisfy the multi-column Scan destinations, so
			// the row-iteration error branch is exercised.
			writeDataRow(conn, []string{"x"})
			writeCommandComplete(conn, "SELECT 1")
		} else {
			writeCommandComplete(conn, "SELECT 0")
		}
	case strings.HasPrefix(up, "INSERT"):
		writeCommandComplete(conn, "INSERT 0 1")
	case strings.HasPrefix(up, "UPDATE"):
		writeCommandComplete(conn, "UPDATE 1")
	case strings.HasPrefix(up, "DELETE"):
		writeCommandComplete(conn, "DELETE 1")
	default:
		// BEGIN / COMMIT / ROLLBACK / SET / etc.
		tag := strings.ToUpper(strings.Fields(up)[0])
		writeCommandComplete(conn, tag)
	}
	writeReady(conn)
}

// --- wire helpers ----------------------------------------------------------

func readN(conn net.Conn, n int) ([]byte, error) {
	if n < 0 {
		return nil, fmt.Errorf("negative read")
	}
	buf := make([]byte, n)
	if _, err := io.ReadFull(conn, buf); err != nil {
		return nil, err
	}
	return buf, nil
}

func readMessage(conn net.Conn) (byte, []byte, error) {
	header, err := readN(conn, 5)
	if err != nil {
		return 0, nil, err
	}
	typ := header[0]
	length := int(binary.BigEndian.Uint32(header[1:]))
	body, err := readN(conn, length-4)
	if err != nil {
		return 0, nil, err
	}
	return typ, body, nil
}

// writeMsgSized writes a typed message with a fixed-size payload.
func writeMsgSized(conn net.Conn, typ byte, size int, fill func([]byte)) {
	payload := make([]byte, size)
	if fill != nil {
		fill(payload)
	}
	header := make([]byte, 5)
	header[0] = typ
	binary.BigEndian.PutUint32(header[1:], uint32(size+4))
	_, _ = conn.Write(header)
	_, _ = conn.Write(payload)
}

func writeParameterStatus(conn net.Conn, name, value string) {
	payload := make([]byte, 0, len(name)+len(value)+2)
	payload = append(payload, name...)
	payload = append(payload, 0)
	payload = append(payload, value...)
	payload = append(payload, 0)
	writeMsgSized(conn, 'S', len(payload), func(b []byte) { copy(b, payload) })
}

func writeRowDescription(conn net.Conn) {
	writeRowDescriptionTyped(conn, "col", 25, -1)
}

func writeRowDescriptionTyped(conn net.Conn, name string, oid uint32, size int16) {
	payload := make([]byte, 0, 64)
	// int16 field count
	payload = append(payload, 0, 1)
	// field name
	payload = append(payload, name...)
	payload = append(payload, 0)
	// table OID (int32) = 0
	payload = append(payload, 0, 0, 0, 0)
	// column attribute number (int16) = 0
	payload = append(payload, 0, 0)
	// data type OID (int32)
	payload = append(payload, byte(oid>>24), byte(oid>>16), byte(oid>>8), byte(oid))
	// data type size (int16)
	payload = append(payload, byte(size>>8), byte(size))
	// type modifier (int32) = -1
	payload = append(payload, 0xff, 0xff, 0xff, 0xff)
	// format code (int16) = 0 (text)
	payload = append(payload, 0, 0)
	writeMsgSized(conn, 'T', len(payload), func(b []byte) { copy(b, payload) })
}

func writeDataRow(conn net.Conn, values []string) {
	payload := make([]byte, 0, 64)
	// int16 column count
	payload = append(payload, 0, byte(len(values)))
	for _, v := range values {
		if v == nullValue {
			// int32 length of -1 encodes SQL NULL.
			payload = append(payload, 0xff, 0xff, 0xff, 0xff)
			continue
		}
		l := len(v)
		payload = append(payload, byte(l>>24), byte(l>>16), byte(l>>8), byte(l))
		payload = append(payload, v...)
	}
	writeMsgSized(conn, 'D', len(payload), func(b []byte) { copy(b, payload) })
}

func writeRowDescriptionOIDs(conn net.Conn, oids []uint32) {
	payload := make([]byte, 0, 16+len(oids)*18)
	// int16 field count
	payload = append(payload, 0, byte(len(oids)))
	for i, oid := range oids {
		name := "c" + strconv.Itoa(i)
		payload = append(payload, name...)
		payload = append(payload, 0)
		// table OID
		payload = append(payload, 0, 0, 0, 0)
		// column attribute number
		payload = append(payload, 0, 0)
		// data type OID
		payload = append(payload, byte(oid>>24), byte(oid>>16), byte(oid>>8), byte(oid))
		// data type size (-1 for variable length types)
		payload = append(payload, 0xff, 0xff)
		// type modifier
		payload = append(payload, 0xff, 0xff, 0xff, 0xff)
		// text format
		payload = append(payload, 0, 0)
	}
	writeMsgSized(conn, 'T', len(payload), func(b []byte) { copy(b, payload) })
}

func writeCommandComplete(conn net.Conn, tag string) {
	payload := append([]byte(tag), 0)
	writeMsgSized(conn, 'C', len(payload), func(b []byte) { copy(b, payload) })
}

func writeReady(conn net.Conn) {
	writeMsgSized(conn, 'Z', 1, func(b []byte) { b[0] = 'I' })
}

// newFakePool builds a database.Pool connected to an in-process fake server
// that uses the simple query protocol.
func newFakePool(t *testing.T) *database.Pool {
	t.Helper()
	return newFakePoolWith(t, 0, false)
}

func newFakePoolWith(t *testing.T, count int64, exists bool) *database.Pool {
	t.Helper()
	f := startFakePG(t)
	f.setCount(count)
	f.setExists(exists)

	return newPoolToServer(t, f)
}

// newFakePoolSeeded builds a fake pool whose server is configured by seed.
func newFakePoolSeeded(t *testing.T, seed func(f *fakePG)) *database.Pool {
	t.Helper()
	f := startFakePG(t)
	if seed != nil {
		seed(f)
	}
	return newPoolToServer(t, f)
}

// newFakePoolRows returns a fake server that yields a single malformed row for
// every plain SELECT, which drives the row-scan error branches.
func newFakePoolRows(t *testing.T) *database.Pool {
	t.Helper()
	f := startFakePG(t)
	f.setSelectRows(true)
	return newPoolToServer(t, f)
}

func newPoolToServer(t *testing.T, f *fakePG) *database.Pool {
	t.Helper()

	cfg, err := pgxpool.ParseConfig("postgres://user:pass@127.0.0.1:5432/db?sslmode=disable")
	require.NoError(t, err)
	// Point the pool at the fake server regardless of the URL above.
	cfg.ConnConfig.Host = "127.0.0.1"
	cfg.ConnConfig.Port = uint16(f.ln.Addr().(*net.TCPAddr).Port)
	cfg.ConnConfig.Database = "db"
	cfg.ConnConfig.User = "user"
	cfg.ConnConfig.Password = "pass"
	cfg.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol
	cfg.MinConns = 0
	cfg.MaxConns = 4
	// Ensure TLS is not attempted.
	cfg.ConnConfig.TLSConfig = nil
	cfg.ConnConfig.Fallbacks = nil

	pool, err := pgxpool.NewWithConfig(context.Background(), cfg)
	require.NoError(t, err)
	t.Cleanup(pool.Close)

	return database.NewPool(pool)
}

// newFailingPool builds a pgx pool whose dialer always fails. It lets the
// repository tests exercise the error branches of every method without
// requiring a live database.
func newFailingPool(t *testing.T) *database.Pool {
	t.Helper()

	cfg, err := pgxpool.ParseConfig("postgres://user:pass@127.0.0.1:5432/db?sslmode=disable")
	require.NoError(t, err)
	cfg.MinConns = 0
	cfg.MaxConns = 1
	cfg.ConnConfig.DialFunc = func(ctx context.Context, network, addr string) (net.Conn, error) {
		return nil, errors.New("test: database unavailable")
	}

	pool, err := pgxpool.NewWithConfig(context.Background(), cfg)
	require.NoError(t, err)
	t.Cleanup(pool.Close)

	return database.NewPool(pool)
}