package main

import "encoding/binary"

// buildIcon 生成 32x32 ICO,避免外带图标文件。
// 运行中为绿色实心圆(白描边),停止为灰色空心圆环,托盘上一眼可辨。
func buildIcon(running bool) []byte {
	const size = 32

	bg := [4]byte{79, 158, 46, 255} // 绿色 RGB(46,158,79)
	if !running {
		bg = [4]byte{120, 120, 120, 255} // 灰色
	}
	white := [4]byte{255, 255, 255, 255}

	rows := make([][]byte, size)
	for y := 0; y < size; y++ {
		row := make([]byte, size*4)
		for x := 0; x < size; x++ {
			var c [4]byte = bg
			switch {
			case x < 2 || x >= size-2 || y < 2 || y >= size-2: // 白色外框
				c = white
			case running:
				if sq(float64(x-16), float64(y-16)) <= 49 {
					c = white // 白色实心内圆
				}
			default:
				d := sq(float64(x-16), float64(y-16))
				if d >= 100 && d <= 144 {
					c = white // 白色圆环
				}
			}
			copy(row[x*4:], c[:])
		}
		rows[y] = row
	}

	// ICO 位图行序自底向上。
	px := make([]byte, 0, size*size*4)
	for y := size - 1; y >= 0; y-- {
		px = append(px, rows[y]...)
	}
	mask := make([]byte, size*size/8) // 全 0 表示不透明

	imgSize := size*size*4 + len(mask)
	buf := make([]byte, 0, 6+16+40+imgSize)
	buf = append(buf, 0, 0, 1, 0, 1, 0) // ICONDIR
	buf = append(buf, byte(size), byte(size), 0, 0, 1, 0, 32, 0)
	buf = binary.LittleEndian.AppendUint32(buf, uint32(40+imgSize))
	buf = binary.LittleEndian.AppendUint32(buf, uint32(6+16))
	buf = binary.LittleEndian.AppendUint32(buf, 40)             // BITMAPINFOHEADER 长度
	buf = binary.LittleEndian.AppendUint32(buf, uint32(size))   // 宽
	buf = binary.LittleEndian.AppendUint32(buf, uint32(size*2)) // 高(2x 含掩码)
	buf = binary.LittleEndian.AppendUint16(buf, 1)              // 颜色平面数
	buf = binary.LittleEndian.AppendUint16(buf, 32)             // 位深
	buf = append(buf, 0, 0, 0, 0)                               // 压缩
	buf = binary.LittleEndian.AppendUint32(buf, uint32(size*size*4))
	buf = binary.LittleEndian.AppendUint32(buf, 0)
	buf = binary.LittleEndian.AppendUint32(buf, 0)
	buf = binary.LittleEndian.AppendUint32(buf, 0)
	buf = binary.LittleEndian.AppendUint32(buf, 0)
	buf = append(buf, px...)
	buf = append(buf, mask...)
	return buf
}

func sq(dx, dy float64) float64 {
	return dx*dx + dy*dy
}
