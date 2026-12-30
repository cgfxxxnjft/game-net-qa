package main

import (
	"context"
	"encoding/binary"
	"fmt"
	"net"
	"sync"
	"sync/atomic"
	"time"
)

type udpFlowKey struct {
	srcIP   [4]byte
	srcPort uint16
	dstIP   [4]byte
	dstPort uint16
}

type rawUdpFlow struct {
	key        udpFlowKey
	conn       *net.UDPConn
	lastActive atomic.Int64 // UnixNano
	closeOnce  sync.Once
}

func (f *rawUdpFlow) close() {
	f.closeOnce.Do(func() {
		_ = f.conn.Close()
	})
}

// RawUdpRelay bypasses gVisor's heavy userspace stack for standard non-fragmented IPv4 UDP flows.
// This dramatically lowers baseline ping and eliminates CPU-contention spikes on mid-end Android phones.
type RawUdpRelay struct {
	ctx             context.Context
	protectSockPath string
	mtu             int
	onDownload      func([]byte)
	activeUdp       *atomic.Int64

	mu      sync.RWMutex
	flows   map[udpFlowKey]*rawUdpFlow
	dialing map[udpFlowKey][][]byte // bounded pending payloads for brand-new flows dialing off tunReadLoop
	stopped bool
	wg      sync.WaitGroup
}

func NewRawUdpRelay(ctx context.Context, protectSockPath string, mtu int, onDownload func([]byte), activeUdp *atomic.Int64) *RawUdpRelay {
	if mtu < 576 {
		mtu = 1500
	}
	return &RawUdpRelay{
		ctx:             ctx,
		protectSockPath: protectSockPath,
		mtu:             mtu,
		onDownload:      onDownload,
		activeUdp:       activeUdp,
		flows:           make(map[udpFlowKey]*rawUdpFlow, 32),
		dialing:         make(map[udpFlowKey][][]byte, 8),
	}
}

func (r *RawUdpRelay) Stop() {
	r.mu.Lock()
	r.stopped = true
	old := r.flows
	r.flows = make(map[udpFlowKey]*rawUdpFlow)
	r.dialing = make(map[udpFlowKey][][]byte)
	r.mu.Unlock()
	for _, f := range old {
		f.close()
	}
	r.wg.Wait()
}

// HandleUpload tries to forward an IPv4 non-fragmented UDP packet directly over a protected OS UDP socket.
// Returns true if handled via fast-path; returns false to fall back cleanly to gVisor (TCP/IPv6/fragmented).
func (r *RawUdpRelay) HandleUpload(pkt []byte) bool {
	if len(pkt) < 28 || (pkt[0]>>4) != 4 {
		return false
	}
	ihl := int(pkt[0]&0x0f) * 4
	if ihl < 20 || len(pkt) < ihl+8 {
		return false
	}
	// Only UDP (proto 17)
	if pkt[9] != 17 {
		return false
	}
	// Skip IPv4 fragments (MF flag or non-zero fragment offset) — let gVisor reassemble them safely.
	fragField := binary.BigEndian.Uint16(pkt[6:8])
	if (fragField & 0x3fff) != 0 {
		return false
	}

	udpLen := int(binary.BigEndian.Uint16(pkt[ihl+4 : ihl+6]))
	if udpLen < 8 || len(pkt) < ihl+udpLen {
		return false
	}

	var key udpFlowKey
	copy(key.srcIP[:], pkt[12:16])
	copy(key.dstIP[:], pkt[16:20])
	key.srcPort = binary.BigEndian.Uint16(pkt[ihl : ihl+2])
	key.dstPort = binary.BigEndian.Uint16(pkt[ihl+2 : ihl+4])
	payload := pkt[ihl+8 : ihl+udpLen]

	// Fast path: existing protected UDP flow (zero allocation, zero blocking!).
	r.mu.RLock()
	if r.stopped {
		r.mu.RUnlock()
		return false
	}
	flow := r.flows[key]
	r.mu.RUnlock()
	if flow != nil {
		flow.lastActive.Store(time.Now().UnixNano())
		if _, err := flow.conn.Write(payload); err != nil {
			r.removeFlow(key, flow)
		}
		return true
	}

	// Slow path (brand-new UDP 4-tuple): queue a copy and dial+protect asynchronously so
	// protectSocket IPC (up to 1500ms timeout) NEVER stalls the 60 Hz tunReadLoop!
	payloadCopy := make([]byte, len(payload))
	copy(payloadCopy, payload)
	r.mu.Lock()
	if r.stopped {
		r.mu.Unlock()
		return false
	}
	if existing := r.flows[key]; existing != nil {
		r.mu.Unlock()
		existing.lastActive.Store(time.Now().UnixNano())
		if _, err := existing.conn.Write(payloadCopy); err != nil {
			r.removeFlow(key, existing)
		}
		return true
	}
	pending, alreadyDialing := r.dialing[key]
	if len(pending) < 8 {
		r.dialing[key] = append(pending, payloadCopy)
	}
	if !alreadyDialing {
		r.wg.Add(1)
		go r.dialAndFlushFlow(key)
	}
	r.mu.Unlock()
	return true
}

func (r *RawUdpRelay) dialAndFlushFlow(key udpFlowKey) {
	defer r.wg.Done()
	dstAddr := fmt.Sprintf("%d.%d.%d.%d:%d", key.dstIP[0], key.dstIP[1], key.dstIP[2], key.dstIP[3], key.dstPort)
	dialer := net.Dialer{
		Timeout: 5 * time.Second,
		Control: makeProtectControl(r.protectSockPath),
	}
	rawConn, err := dialer.DialContext(r.ctx, "udp4", dstAddr)
	if err != nil {
		r.mu.Lock()
		delete(r.dialing, key)
		r.mu.Unlock()
		return
	}
	udpConn, ok := rawConn.(*net.UDPConn)
	if !ok {
		_ = rawConn.Close()
		r.mu.Lock()
		delete(r.dialing, key)
		r.mu.Unlock()
		return
	}
	_ = udpConn.SetReadBuffer(262144)
	_ = udpConn.SetWriteBuffer(262144)

	flow := &rawUdpFlow{
		key:  key,
		conn: udpConn,
	}
	flow.lastActive.Store(time.Now().UnixNano())

	r.mu.Lock()
	pending := r.dialing[key]
	delete(r.dialing, key)
	if r.stopped {
		r.mu.Unlock()
		flow.close()
		return
	}
	if existing, exists := r.flows[key]; exists {
		r.mu.Unlock()
		flow.close()
		for _, p := range pending {
			existing.lastActive.Store(time.Now().UnixNano())
			if _, werr := existing.conn.Write(p); werr != nil {
				r.removeFlow(key, existing)
				break
			}
		}
		return
	}
	r.flows[key] = flow
	r.wg.Add(1)
	r.mu.Unlock()

	if r.activeUdp != nil {
		r.activeUdp.Add(1)
	}
	go r.readLoop(flow)
	for _, p := range pending {
		flow.lastActive.Store(time.Now().UnixNano())
		if _, werr := flow.conn.Write(p); werr != nil {
			r.removeFlow(key, flow)
			break
		}
	}
}

func (r *RawUdpRelay) removeFlow(key udpFlowKey, flow *rawUdpFlow) {
	r.mu.Lock()
	if cur, ok := r.flows[key]; ok && cur == flow {
		delete(r.flows, key)
	}
	r.mu.Unlock()
	flow.close()
}

func (r *RawUdpRelay) readLoop(flow *rawUdpFlow) {
	defer func() {
		r.removeFlow(flow.key, flow)
		if r.activeUdp != nil {
			r.activeUdp.Add(-1)
		}
		r.wg.Done()
	}()

	idleTimeout := 60 * time.Second
	if flow.key.dstPort == 53 {
		idleTimeout = 15 * time.Second
	}

	// Pre-allocate packet buffer with 28-byte IPv4+UDP header headroom so we do zero extra copy on download.
	buf := make([]byte, 28+65507)
	var ipID uint16 = 1

	for {
		_ = flow.conn.SetReadDeadline(time.Now().Add(idleTimeout))
		n, err := flow.conn.Read(buf[28:])
		if err != nil {
			if ne, ok := err.(net.Error); ok && ne.Timeout() {
				lastNs := flow.lastActive.Load()
				if time.Since(time.Unix(0, lastNs)) < idleTimeout {
					continue
				}
			}
			return
		}
		if n < 0 {
			continue
		}
		flow.lastActive.Store(time.Now().UnixNano())
		ipID++

		totalLen := 28 + n
		if totalLen > 65535 {
			continue
		}
		// Build reply IPv4+UDP header: server (dstIP:dstPort) -> device (srcIP:srcPort).
		buildIPv4UDPPacketHeader(
			buf[:totalLen],
			flow.key.dstIP,
			flow.key.dstPort,
			flow.key.srcIP,
			flow.key.srcPort,
			ipID,
		)
		if totalLen <= r.mtu {
			r.onDownload(buf[:totalLen])
			continue
		}
		// Fragment oversized >MTU UDP replies cleanly into IPv4 fragments so Android TUN never drops them!
		maxFragPayload := ((r.mtu - 20) / 8) * 8
		if maxFragPayload < 8 {
			r.onDownload(buf[:totalLen])
			continue
		}
		udpSeg := buf[20:totalLen]
		fragBuf := make([]byte, 20+maxFragPayload)
		for off := 0; off < len(udpSeg); off += maxFragPayload {
			end := off + maxFragPayload
			more := true
			if end >= len(udpSeg) {
				end = len(udpSeg)
				more = false
			}
			chunk := udpSeg[off:end]
			fragLen := 20 + len(chunk)
			frag := fragBuf[:fragLen]
			copy(frag[0:20], buf[0:20])
			binary.BigEndian.PutUint16(frag[2:4], uint16(fragLen))
			flagsOff := uint16(off / 8)
			if more {
				flagsOff |= 0x2000 // More Fragments (MF), DF cleared
			}
			binary.BigEndian.PutUint16(frag[6:8], flagsOff)
			frag[10] = 0
			frag[11] = 0
			binary.BigEndian.PutUint16(frag[10:12], ipv4Checksum(frag[0:20]))
			copy(frag[20:], chunk)
			r.onDownload(frag)
		}
	}
}

// buildIPv4UDPPacketHeader writes a valid 20B IPv4 + 8B UDP header with exact IPv4 & UDP checksums
// into pkt[0:28], where pkt[28:] already contains the UDP payload.
func buildIPv4UDPPacketHeader(pkt []byte, srcIP [4]byte, srcPort uint16, dstIP [4]byte, dstPort uint16, ipID uint16) {
	totalLen := len(pkt)
	udpLen := totalLen - 20

	// IPv4 Header (20 bytes)
	pkt[0] = 0x45 // Version 4, IHL 5 (20 bytes)
	pkt[1] = 0x00 // DSCP/ECN
	binary.BigEndian.PutUint16(pkt[2:4], uint16(totalLen))
	binary.BigEndian.PutUint16(pkt[4:6], ipID)
	binary.BigEndian.PutUint16(pkt[6:8], 0x4000) // Don't Fragment
	pkt[8] = 64                                  // TTL
	pkt[9] = 17                                  // IPPROTO_UDP
	pkt[10] = 0
	pkt[11] = 0
	copy(pkt[12:16], srcIP[:])
	copy(pkt[16:20], dstIP[:])
	binary.BigEndian.PutUint16(pkt[10:12], ipv4Checksum(pkt[0:20]))

	// UDP Header (8 bytes)
	binary.BigEndian.PutUint16(pkt[20:22], srcPort)
	binary.BigEndian.PutUint16(pkt[22:24], dstPort)
	binary.BigEndian.PutUint16(pkt[24:26], uint16(udpLen))
	pkt[26] = 0
	pkt[27] = 0
	csum := udpIPv4Checksum(srcIP, dstIP, pkt[20:totalLen])
	if csum == 0 {
		csum = 0xffff
	}
	binary.BigEndian.PutUint16(pkt[26:28], csum)
}

func ipv4Checksum(hdr []byte) uint16 {
	var sum uint32
	for i := 0; i < len(hdr); i += 2 {
		sum += uint32(binary.BigEndian.Uint16(hdr[i : i+2]))
	}
	for (sum >> 16) != 0 {
		sum = (sum & 0xffff) + (sum >> 16)
	}
	return ^uint16(sum)
}

func udpIPv4Checksum(srcIP, dstIP [4]byte, udpSeg []byte) uint16 {
	var sum uint32
	// Pseudo-header: srcIP + dstIP + zero/proto(17) + udpLen
	sum += uint32(binary.BigEndian.Uint16(srcIP[0:2]))
	sum += uint32(binary.BigEndian.Uint16(srcIP[2:4]))
	sum += uint32(binary.BigEndian.Uint16(dstIP[0:2]))
	sum += uint32(binary.BigEndian.Uint16(dstIP[2:4]))
	sum += 17 // IPPROTO_UDP
	sum += uint32(len(udpSeg))

	n := len(udpSeg)
	for i := 0; i+1 < n; i += 2 {
		sum += uint32(binary.BigEndian.Uint16(udpSeg[i : i+2]))
	}
	if n%2 == 1 {
		sum += uint32(udpSeg[n-1]) << 8
	}
	for (sum >> 16) != 0 {
		sum = (sum & 0xffff) + (sum >> 16)
	}
	return ^uint16(sum)
}
