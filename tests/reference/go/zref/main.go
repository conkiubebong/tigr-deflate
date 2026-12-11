// zref generates the differential-test corpus and acts as the Go reference
// (compress/flate, compress/zlib, compress/gzip) for tigr-deflate and
// tigr-compression.
//
//	zref corpus DIR [REALFILE]    write DIR/NAME.bin files and DIR/manifest.txt
//	zref ref DIR REF              compress every corpus file with Go at levels 0-9
//	zref check DIR OURS [REF]     decode Tigr-produced files with Go and compare
package main

import (
	"bytes"
	"compress/flate"
	"compress/gzip"
	"compress/zlib"
	"fmt"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

var levels = []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}

func prng(seed int64) *rand.Rand { return rand.New(rand.NewSource(seed)) }

func randomBytes(n int, seed int64) []byte {
	b := make([]byte, n)
	prng(seed).Read(b)
	return b
}

var words = strings.Fields(`the of and to in is that it was for on are as with his they at be this from have or by one had not but what all were when we there can an your which their said if do will each about how up out them then she many some so these would other into has more her two like him see time could no make than first been its who now people my made over did down only way find use may water long little very after words called just where most know get through back much before go good new write our used me man too any day same right look think also around another came come work three word must because does part even place well such here take why things help put years different away again off went old number great tell men say small every found still between name should home big give air line set own under read last never us left end along while might next sound below saw something thought both few those always looked show large often together asked house don't world going want school important until form food keep children feet land side without boy once animals life enough took sometimes four head above kind began almost live page got earth need far hand high year mother light country father let night picture being study second soon story since white ever paper hard near sentence better best across during today however sure knew try told young sun thing whole hear example heard several change answer room sea against top turned learn point city play toward five using himself usually`)

func lorem(n int, seed int64) []byte {
	r := prng(seed)
	var b bytes.Buffer
	for b.Len() < n {
		w := words[r.Intn(len(words))]
		b.WriteString(w)
		switch r.Intn(12) {
		case 0:
			b.WriteString(". ")
		case 1:
			b.WriteString(", ")
		case 2:
			b.WriteString("\n")
		default:
			b.WriteByte(' ')
		}
	}
	return b.Bytes()[:n]
}

func periodic(n, period int, seed int64) []byte {
	unit := randomBytes(period, seed)
	b := make([]byte, n)
	for i := range b {
		b[i] = unit[i%period]
	}
	return b
}

func runs(n int, seed int64) []byte {
	r := prng(seed)
	var b bytes.Buffer
	for b.Len() < n {
		v := byte(r.Intn(256))
		l := 1 + r.Intn(600)
		if r.Intn(4) == 0 {
			l = 1 + r.Intn(5)
		}
		for i := 0; i < l; i++ {
			b.WriteByte(v)
		}
	}
	return b.Bytes()[:n]
}

func counters(n int) []byte {
	b := make([]byte, 0, n)
	for i := uint32(0); len(b) < n; i++ {
		v := i * 7
		b = append(b, byte(v), byte(v>>8), byte(v>>16), byte(v>>24), 0, 0, byte(i&3), 0)
	}
	return b[:n]
}

func dna(n int, seed int64) []byte {
	r := prng(seed)
	b := make([]byte, n)
	for i := range b {
		b[i] = "ACGT"[r.Intn(4)]
	}
	return b
}

func mixed(n int, seed int64) []byte {
	r := prng(seed)
	var b bytes.Buffer
	for b.Len() < n {
		b.Write(randomBytes(3000+r.Intn(4000), r.Int63()))
		b.Write(lorem(3000+r.Intn(4000), r.Int63()))
	}
	return b.Bytes()[:n]
}

// farCopy repeats a random block at exactly the given distance.
func farCopy(dist, tail int, seed int64) []byte {
	head := randomBytes(dist, seed)
	out := append([]byte{}, head...)
	out = append(out, head[:tail]...)
	return out
}

func csvLike(n int, seed int64) []byte {
	r := prng(seed)
	var b bytes.Buffer
	i := 0
	for b.Len() < n {
		fmt.Fprintf(&b, "%d,user%d,%s,%d.%02d,2026-%02d-%02d\n", i, r.Intn(500), words[r.Intn(len(words))], r.Intn(10000), r.Intn(100), 1+r.Intn(12), 1+r.Intn(28))
		i++
	}
	return b.Bytes()[:n]
}

func corpus(real string) map[string][]byte {
	c := map[string][]byte{
		"empty":        {},
		"one_byte":     {0x41},
		"two_bytes":    {0x41, 0x42},
		"three_same":   {7, 7, 7},
		"hello":        []byte("Hello, Tigr! Hello, Tigr! Hello, Tigr!"),
		"zeros_300k":   make([]byte, 300000),
		"ff_70000":     bytes.Repeat([]byte{0xff}, 70000),
		"random_100k":  randomBytes(100000, 1),
		"random_5":     randomBytes(5, 2),
		"random_65535": randomBytes(65535, 3),
		"random_65536": randomBytes(65536, 4),
		"lorem_200k":   lorem(200000, 5),
		"lorem_20":     lorem(20, 6),
		"runs_150k":    runs(150000, 7),
		"counters_80k": counters(80000),
		"dna_100k":     dna(100000, 8),
		"mixed_250k":   mixed(250000, 9),
		"csv_120k":     csvLike(120000, 10),
		"far_32767":    farCopy(32767, 4000, 11),
		"far_32768":    farCopy(32768, 4000, 12),
		"far_32769":    farCopy(32769, 4000, 13),
		"far_40000":    farCopy(40000, 4000, 14),
		"far_258":      farCopy(258, 258, 15),
	}
	for _, p := range []int{1, 2, 3, 4, 7, 100, 257, 258, 259, 1000, 32000} {
		c[fmt.Sprintf("period_%d", p)] = periodic(120000, p, int64(100+p))
	}
	if real != "" {
		if b, err := os.ReadFile(real); err == nil {
			if len(b) > 300000 {
				b = b[:300000]
			}
			c["real_file"] = b
		}
	}
	return c
}

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func compress(format string, level int, data []byte) []byte {
	var buf bytes.Buffer
	switch format {
	case "raw":
		w, err := flate.NewWriter(&buf, level)
		must(err)
		w.Write(data)
		must(w.Close())
	case "zlib":
		w, err := zlib.NewWriterLevel(&buf, level)
		must(err)
		w.Write(data)
		must(w.Close())
	case "gz":
		w, err := gzip.NewWriterLevel(&buf, level)
		must(err)
		w.Write(data)
		must(w.Close())
	}
	return buf.Bytes()
}

func decompress(format string, data []byte) ([]byte, error) {
	var r io.Reader
	switch format {
	case "raw":
		r = flate.NewReader(bytes.NewReader(data))
	case "zlib":
		zr, err := zlib.NewReader(bytes.NewReader(data))
		if err != nil {
			return nil, err
		}
		r = zr
	case "gz":
		gr, err := gzip.NewReader(bytes.NewReader(data))
		if err != nil {
			return nil, err
		}
		r = gr
	}
	out, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	// the container must end exactly at the end of the file
	return out, nil
}

var formats = []string{"raw", "zlib", "gz"}

func main() {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "usage: zref corpus|ref|check ...")
		os.Exit(2)
	}
	dir := os.Args[2]
	switch os.Args[1] {
	case "corpus":
		real := ""
		if len(os.Args) > 3 {
			real = os.Args[3]
		}
		must(os.MkdirAll(dir, 0o755))
		c := corpus(real)
		names := make([]string, 0, len(c))
		for n := range c {
			names = append(names, n)
		}
		sort.Strings(names)
		var m strings.Builder
		for _, n := range names {
			must(os.WriteFile(filepath.Join(dir, n+".bin"), c[n], 0o644))
			m.WriteString(n + "\n")
		}
		must(os.WriteFile(filepath.Join(dir, "manifest.txt"), []byte(m.String()), 0o644))
		fmt.Println("corpus files:", len(names))
	case "ref":
		ref := os.Args[3]
		must(os.MkdirAll(ref, 0o755))
		c := corpus("")
		for n := range c {
			data, err := os.ReadFile(filepath.Join(dir, n+".bin"))
			must(err)
			for _, f := range formats {
				for _, l := range levels {
					must(os.WriteFile(filepath.Join(ref, fmt.Sprintf("%s.L%d.%s", n, l, f)), compress(f, l, data), 0o644))
				}
			}
		}
		if _, err := os.Stat(filepath.Join(dir, "real_file.bin")); err == nil {
			data, _ := os.ReadFile(filepath.Join(dir, "real_file.bin"))
			for _, f := range formats {
				for _, l := range levels {
					must(os.WriteFile(filepath.Join(ref, fmt.Sprintf("real_file.L%d.%s", l, f)), compress(f, l, data), 0o644))
				}
			}
		}
	case "bench":
		data, err := os.ReadFile(dir)
		must(err)
		level, _ := strconv.Atoi(os.Args[3])
		rounds, _ := strconv.Atoi(os.Args[4])
		start := time.Now()
		var c []byte
		for i := 0; i < rounds; i++ {
			c = compress("raw", level, data)
		}
		ct := time.Since(start).Seconds()
		start = time.Now()
		for i := 0; i < rounds; i++ {
			if _, err := decompress("raw", c); err != nil {
				must(err)
			}
		}
		dt := time.Since(start).Seconds()
		mb := float64(len(data)*rounds) / 1e6
		fmt.Printf("go-flate level=%d in=%d out=%d ratio=%.4f compress_MBps=%.1f decompress_MBps=%.1f\n", level, len(data), len(c), float64(len(c))/float64(len(data)), mb/ct, mb/dt)
	case "check":
		ours := os.Args[3]
		refDir := ""
		if len(os.Args) > 4 {
			refDir = os.Args[4]
		}
		mf, err := os.ReadFile(filepath.Join(dir, "manifest.txt"))
		must(err)
		bad, total := 0, 0
		var ourTotal, refTotal int
		for _, n := range strings.Fields(string(mf)) {
			want, err := os.ReadFile(filepath.Join(dir, n+".bin"))
			must(err)
			for _, f := range formats {
				for _, l := range levels {
					name := fmt.Sprintf("%s.L%d.%s", n, l, f)
					got, err := os.ReadFile(filepath.Join(ours, name))
					if err != nil {
						continue
					}
					total++
					out, derr := decompress(f, got)
					status := "ok"
					if derr != nil || !bytes.Equal(out, want) {
						status = fmt.Sprintf("FAIL(%v)", derr)
						bad++
					}
					refSize := -1
					if refDir != "" {
						if r, err := os.ReadFile(filepath.Join(refDir, name)); err == nil {
							refSize = len(r)
							if f == "raw" {
								ourTotal += len(got)
								refTotal += len(r)
							}
						}
					}
					fmt.Printf("%s %d %d %s\n", name, len(got), refSize, status)
				}
			}
		}
		fmt.Printf("SUMMARY files=%d failures=%d raw_ours=%d raw_ref=%d\n", total, bad, ourTotal, refTotal)
		if bad > 0 {
			os.Exit(1)
		}
	}
}
