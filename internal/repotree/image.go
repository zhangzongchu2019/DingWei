package repotree

import (
	"bytes"
	"encoding/binary"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
)

const (
	ImageMaxBytes       int64 = 2 << 20
	ImageMaxDimension         = 4096
	ImageMaxPixels            = 16777216
	PageMaxActivePixels       = 67108864
)

type ImageInfo struct {
	MIME     string `json:"mime"`
	Width    int    `json:"width"`
	Height   int    `json:"height"`
	Pixels   int    `json:"pixels"`
	Animated bool   `json:"animated"`
}

func imageDimensions(mime string, width, height int, animated bool) (ImageInfo, error) {
	if width <= 0 || height <= 0 || width > ImageMaxDimension || height > ImageMaxDimension {
		return ImageInfo{}, ErrLimit
	}
	pixels := int64(width) * int64(height)
	if pixels > ImageMaxPixels {
		return ImageInfo{}, ErrLimit
	}
	return ImageInfo{MIME: mime, Width: width, Height: height, Pixels: int(pixels), Animated: animated}, nil
}

// InspectImage performs only bounded header/config parsing; it never decodes
// pixels. ReadBlob has already enforced the 2MiB object bound. DecodeConfig reads
// the real format prefix, then the format-specific full consistency checks below
// run before any browser Image/createImageBitmap object can be constructed.
func InspectImage(raw []byte) (ImageInfo, error) {
	if len(raw) == 0 || int64(len(raw)) > ImageMaxBytes {
		return ImageInfo{}, ErrLimit
	}
	if bytes.HasPrefix(raw, []byte("RIFF")) {
		return inspectWebP(raw)
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil {
		return ImageInfo{}, ErrInvalid
	}
	var mime string
	animated := false
	switch format {
	case "png":
		mime = "image/png"
		var err error
		animated, err = inspectPNG(raw)
		if err != nil {
			return ImageInfo{}, err
		}
	case "jpeg":
		mime = "image/jpeg"
		if err := inspectJPEG(raw, cfg.Width, cfg.Height); err != nil {
			return ImageInfo{}, err
		}
	case "gif":
		mime = "image/gif"
		animated, err := inspectGIF(raw, cfg.Width, cfg.Height)
		if err != nil {
			return ImageInfo{}, err
		}
		return imageDimensions(mime, cfg.Width, cfg.Height, animated)
	default:
		return ImageInfo{}, ErrInvalid
	}
	return imageDimensions(mime, cfg.Width, cfg.Height, animated)
}

func inspectJPEG(raw []byte, width, height int) error {
	if len(raw) < 4 || !bytes.HasPrefix(raw, []byte{0xff, 0xd8}) || !bytes.HasSuffix(raw, []byte{0xff, 0xd9}) {
		return ErrInvalid
	}
	sofSeen := false
	for offset := 2; offset < len(raw); {
		if raw[offset] != 0xff {
			return ErrInvalid
		}
		for offset < len(raw) && raw[offset] == 0xff {
			offset++
		}
		if offset >= len(raw) {
			return ErrInvalid
		}
		marker := raw[offset]
		offset++
		if marker == 0xd9 {
			if !sofSeen {
				return ErrInvalid
			}
			return nil
		}
		if marker == 0xda { // Entropy-coded scan follows; DecodeConfig checked its frame.
			if !sofSeen {
				return ErrInvalid
			}
			return nil
		}
		if marker == 0x01 || marker >= 0xd0 && marker <= 0xd7 {
			continue
		}
		if len(raw)-offset < 2 {
			return ErrInvalid
		}
		length := int(binary.BigEndian.Uint16(raw[offset : offset+2]))
		if length < 2 || length > len(raw)-offset {
			return ErrInvalid
		}
		data := raw[offset+2 : offset+length]
		isSOF := marker >= 0xc0 && marker <= 0xcf && marker != 0xc4 && marker != 0xc8 && marker != 0xcc
		if isSOF {
			if len(data) < 5 {
				return ErrInvalid
			}
			h := int(binary.BigEndian.Uint16(data[1:3]))
			w := int(binary.BigEndian.Uint16(data[3:5]))
			if w != width || h != height {
				return ErrInvalid
			}
			sofSeen = true
		}
		offset += length
	}
	return ErrInvalid
}

func inspectPNG(raw []byte) (bool, error) {
	if len(raw) < 45 || !bytes.Equal(raw[:8], []byte{137, 80, 78, 71, 13, 10, 26, 10}) || binary.BigEndian.Uint32(raw[8:12]) != 13 || string(raw[12:16]) != "IHDR" {
		return false, ErrInvalid
	}
	offset := 8
	seenIHDR, seenIEND := false, false
	animated := false
	for offset < len(raw) {
		if len(raw)-offset < 12 {
			return false, ErrInvalid
		}
		length := int(binary.BigEndian.Uint32(raw[offset : offset+4]))
		if length < 0 || length > len(raw)-offset-12 {
			return false, ErrInvalid
		}
		kind := string(raw[offset+4 : offset+8])
		if kind == "IHDR" {
			if seenIHDR || offset != 8 || length != 13 {
				return false, ErrInvalid
			}
			seenIHDR = true
		}
		if kind == "acTL" {
			animated = true
		}
		offset += 12 + length
		if kind == "IEND" {
			if length != 0 || offset != len(raw) {
				return false, ErrInvalid
			}
			seenIEND = true
			break
		}
	}
	if !seenIHDR || !seenIEND {
		return false, ErrInvalid
	}
	return animated, nil
}

func gifSubBlocks(raw []byte, offset int) (int, error) {
	for {
		if offset >= len(raw) {
			return 0, ErrInvalid
		}
		n := int(raw[offset])
		offset++
		if n == 0 {
			return offset, nil
		}
		if n > len(raw)-offset {
			return 0, ErrInvalid
		}
		offset += n
	}
}

func inspectGIF(raw []byte, canvasWidth, canvasHeight int) (bool, error) {
	if len(raw) < 14 || !bytes.HasPrefix(raw, []byte("GIF87a")) && !bytes.HasPrefix(raw, []byte("GIF89a")) {
		return false, ErrInvalid
	}
	packed := raw[10]
	offset := 13
	if packed&0x80 != 0 {
		offset += 3 * (1 << ((packed & 7) + 1))
	}
	if offset > len(raw) {
		return false, ErrInvalid
	}
	images := 0
	for offset < len(raw) {
		switch raw[offset] {
		case 0x2c:
			images++
			if len(raw)-offset < 10 {
				return false, ErrInvalid
			}
			left := int(binary.LittleEndian.Uint16(raw[offset+1 : offset+3]))
			top := int(binary.LittleEndian.Uint16(raw[offset+3 : offset+5]))
			width := int(binary.LittleEndian.Uint16(raw[offset+5 : offset+7]))
			height := int(binary.LittleEndian.Uint16(raw[offset+7 : offset+9]))
			if width <= 0 || height <= 0 || width > ImageMaxDimension || height > ImageMaxDimension || int64(width)*int64(height) > ImageMaxPixels || left+width > canvasWidth || top+height > canvasHeight {
				return false, ErrLimit
			}
			local := raw[offset+9]
			offset += 10
			if local&0x80 != 0 {
				offset += 3 * (1 << ((local & 7) + 1))
			}
			if offset >= len(raw) {
				return false, ErrInvalid
			}
			offset++ // LZW minimum code size
			var err error
			offset, err = gifSubBlocks(raw, offset)
			if err != nil {
				return false, err
			}
		case 0x21:
			if len(raw)-offset < 2 {
				return false, ErrInvalid
			}
			offset += 2
			var err error
			offset, err = gifSubBlocks(raw, offset)
			if err != nil {
				return false, err
			}
		case 0x3b:
			if offset != len(raw)-1 || images == 0 {
				return false, ErrInvalid
			}
			return images > 1, nil
		default:
			return false, ErrInvalid
		}
	}
	return false, ErrInvalid
}

func inspectWebP(raw []byte) (ImageInfo, error) {
	if len(raw) < 20 || string(raw[8:12]) != "WEBP" || int(binary.LittleEndian.Uint32(raw[4:8]))+8 != len(raw) {
		return ImageInfo{}, ErrInvalid
	}
	width, height, animated := 0, 0, false
	hasFrame, sawANIM, animationFrames := false, false, 0
	offset := 12
	for offset < len(raw) {
		if len(raw)-offset < 8 {
			return ImageInfo{}, ErrInvalid
		}
		kind := string(raw[offset : offset+4])
		length := int(binary.LittleEndian.Uint32(raw[offset+4 : offset+8]))
		payload := offset + 8
		if length < 0 || length > len(raw)-payload {
			return ImageInfo{}, ErrInvalid
		}
		data := raw[payload : payload+length]
		switch kind {
		case "VP8X":
			if length != 10 || width != 0 {
				return ImageInfo{}, ErrInvalid
			}
			animated = data[0]&0x02 != 0
			width = 1 + int(data[4]) + int(data[5])<<8 + int(data[6])<<16
			height = 1 + int(data[7]) + int(data[8])<<8 + int(data[9])<<16
		case "VP8 ":
			hasFrame = true
			if width != 0 || length < 10 || !bytes.Equal(data[3:6], []byte{0x9d, 0x01, 0x2a}) {
				return ImageInfo{}, ErrInvalid
			}
			width = int(binary.LittleEndian.Uint16(data[6:8]) & 0x3fff)
			height = int(binary.LittleEndian.Uint16(data[8:10]) & 0x3fff)
		case "VP8L":
			hasFrame = true
			if width != 0 || length < 5 || data[0] != 0x2f {
				return ImageInfo{}, ErrInvalid
			}
			bits := binary.LittleEndian.Uint32(data[1:5])
			width = int(bits&0x3fff) + 1
			height = int((bits>>14)&0x3fff) + 1
		case "ANIM":
			animated = true
			sawANIM = true
		case "ANMF":
			if length < 16 {
				return ImageInfo{}, ErrInvalid
			}
			hasFrame = true
			animationFrames++
		}
		offset = payload + length
		if length&1 != 0 {
			offset++
		}
		if offset > len(raw) {
			return ImageInfo{}, ErrInvalid
		}
	}
	if offset != len(raw) || width == 0 || height == 0 || !hasFrame || animated && (!sawANIM || animationFrames == 0) || !animated && (sawANIM || animationFrames != 0) {
		return ImageInfo{}, ErrInvalid
	}
	return imageDimensions("image/webp", width, height, animated)
}
