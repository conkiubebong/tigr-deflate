// Rust reference for tigr-deflate / tigr-compression: flate2 over the C zlib library.
//
//   zref ref CORPUS REF            compress every corpus file at levels 0-9 (raw, zlib, gz)
//   zref check CORPUS OURS [REF]   decode Tigr-produced files and compare with the corpus
//   zref bench FILE LEVEL N        time N rounds of compress and decompress, print MB/s and ratio
use flate2::read::{DeflateDecoder, GzDecoder, ZlibDecoder};
use flate2::write::{DeflateEncoder, GzEncoder, ZlibEncoder};
use flate2::Compression;
use std::fs;
use std::io::{Read, Write};
use std::path::Path;
use std::time::Instant;

const FORMATS: [&str; 3] = ["raw", "zlib", "gz"];

fn compress(format: &str, level: u32, data: &[u8]) -> Vec<u8> {
    let lv = Compression::new(level);
    match format {
        "raw" => {
            let mut w = DeflateEncoder::new(Vec::new(), lv);
            w.write_all(data).unwrap();
            w.finish().unwrap()
        }
        "zlib" => {
            let mut w = ZlibEncoder::new(Vec::new(), lv);
            w.write_all(data).unwrap();
            w.finish().unwrap()
        }
        _ => {
            let mut w = GzEncoder::new(Vec::new(), lv);
            w.write_all(data).unwrap();
            w.finish().unwrap()
        }
    }
}

fn decompress(format: &str, data: &[u8]) -> std::io::Result<Vec<u8>> {
    let mut out = Vec::new();
    match format {
        "raw" => DeflateDecoder::new(data).read_to_end(&mut out)?,
        "zlib" => ZlibDecoder::new(data).read_to_end(&mut out)?,
        _ => GzDecoder::new(data).read_to_end(&mut out)?,
    };
    Ok(out)
}

fn names(corpus: &Path) -> Vec<String> {
    fs::read_to_string(corpus.join("manifest.txt"))
        .unwrap()
        .split_whitespace()
        .map(|s| s.to_string())
        .collect()
}

fn main() {
    let a: Vec<String> = std::env::args().collect();
    match a[1].as_str() {
        "ref" => {
            let corpus = Path::new(&a[2]);
            let refd = Path::new(&a[3]);
            fs::create_dir_all(refd).unwrap();
            for n in names(corpus) {
                let data = fs::read(corpus.join(format!("{n}.bin"))).unwrap();
                for f in FORMATS {
                    for l in 0..=9u32 {
                        fs::write(refd.join(format!("{n}.L{l}.{f}")), compress(f, l, &data)).unwrap();
                    }
                }
            }
        }
        "check" => {
            let corpus = Path::new(&a[2]);
            let ours = Path::new(&a[3]);
            let refd = a.get(4).map(Path::new);
            let (mut total, mut bad, mut our_raw, mut ref_raw) = (0, 0, 0usize, 0usize);
            for n in names(corpus) {
                let want = fs::read(corpus.join(format!("{n}.bin"))).unwrap();
                for f in FORMATS {
                    for l in 0..=9u32 {
                        let name = format!("{n}.L{l}.{f}");
                        let Ok(got) = fs::read(ours.join(&name)) else { continue };
                        total += 1;
                        let ok = matches!(decompress(f, &got), Ok(ref v) if *v == want);
                        let mut refsize: i64 = -1;
                        if let Some(r) = refd {
                            if let Ok(rb) = fs::read(r.join(&name)) {
                                refsize = rb.len() as i64;
                                if f == "raw" {
                                    our_raw += got.len();
                                    ref_raw += rb.len();
                                }
                            }
                        }
                        if !ok {
                            bad += 1;
                        }
                        println!("{name} {} {refsize} {}", got.len(), if ok { "ok" } else { "FAIL" });
                    }
                }
            }
            println!("SUMMARY files={total} failures={bad} raw_ours={our_raw} raw_ref={ref_raw}");
            if bad > 0 {
                std::process::exit(1);
            }
        }
        "bench" => {
            let data = fs::read(&a[2]).unwrap();
            let level: u32 = a[3].parse().unwrap();
            let rounds: usize = a[4].parse().unwrap();
            let t = Instant::now();
            let mut c = Vec::new();
            for _ in 0..rounds {
                c = compress("raw", level, &data);
            }
            let ct = t.elapsed().as_secs_f64();
            let t = Instant::now();
            for _ in 0..rounds {
                let _ = decompress("raw", &c).unwrap();
            }
            let dt = t.elapsed().as_secs_f64();
            let mb = (data.len() * rounds) as f64 / 1e6;
            println!(
                "rust-zlib level={level} in={} out={} ratio={:.4} compress_MBps={:.1} decompress_MBps={:.1}",
                data.len(), c.len(), c.len() as f64 / data.len() as f64, mb / ct, mb / dt
            );
        }
        _ => panic!("unknown command"),
    }
}
