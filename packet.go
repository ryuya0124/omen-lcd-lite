package main

const (
	reportSize  = 1024
	headerSize  = 11
	payloadSize = reportSize - headerSize

	reportID  = 0x02
	cmdShowJP = 0x6e // show a JPEG without storing it in the device
)

// packetCount returns the number of HID reports needed for n bytes.
func packetCount(n int) int { return (n + payloadSize - 1) / payloadSize }

// fillPacket writes report number i of the JPEG into buf.
//
//	0    report ID
//	1    command
//	2-5  JPEG length, big endian
//	6-8  packet number, big endian
//	9-10 payload length, big endian
//	11-  payload, zero padded
func fillPacket(buf *[reportSize]byte, jpg []byte, i int) {
	clear(buf[:])
	n := len(jpg)
	part := jpg[i*payloadSize : min(n, (i+1)*payloadSize)]
	buf[0], buf[1] = reportID, cmdShowJP
	buf[2], buf[3], buf[4], buf[5] = byte(n>>24), byte(n>>16), byte(n>>8), byte(n)
	buf[6], buf[7], buf[8] = byte(i>>16), byte(i>>8), byte(i)
	buf[9], buf[10] = byte(len(part)>>8), byte(len(part))
	copy(buf[headerSize:], part)
}

// fillBrightness builds the display settings report exactly as HP's program
// sends it at every start: brightness in percent, no rotation, 25 fps. HP's
// program sets the brightness to 0 when the PC sleeps, and pictures alone do
// not bring it back.
func fillBrightness(b *[reportSize]byte, percent int) {
	*b = [reportSize]byte{0: 0x02, 1: 0x0F, 5: 1, 8: 1, 10: 8, 11: 4, 12: byte(percent), 18: 25}
}
