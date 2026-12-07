//! Times an ODict dictionary as the reader would use it: open (the file read and decompressed), its contents reached,
//! then every query in a file looked up and its definitions read.
//!
//!     odict-bench DICT.odict QUERIES.txt
use odict::{lookup::LookupOptions, OpenDictionary};
use std::time::{Duration, Instant};

fn rss() -> String {
    std::fs::read_to_string("/proc/self/status").unwrap_or_default().lines()
        .filter(|l| l.starts_with("VmRSS") || l.starts_with("VmHWM"))
        .map(|l| l.split_whitespace().collect::<Vec<_>>().join(" ")).collect::<Vec<_>>().join(", ")
}

fn ms(d: Duration) -> f64 { d.as_micros() as f64 / 1000.0 }

fn stats(mut ds: Vec<Duration>) -> String {
    if ds.is_empty() { return "-".into(); }
    ds.sort();
    let sum: Duration = ds.iter().sum();
    format!("mean {:.2} ms, p95 {:.2}, max {:.2}", ms(sum / ds.len() as u32), ms(ds[ds.len() * 95 / 100]), ms(ds[ds.len() - 1]))
}

fn main() {
    let a: Vec<String> = std::env::args().collect();
    let t = Instant::now();
    let d = OpenDictionary::from_path(&a[1]).expect("open");
    let open = t.elapsed();
    let t = Instant::now();
    let c = d.contents().expect("contents");
    let contents = t.elapsed();
    println!("{}: {} entries; open (read, decompressed) {:.1} ms, contents {:.1} ms; {}", a[1], c.entries.len(), ms(open), ms(contents), rss());
    let qs = std::fs::read_to_string(&a[2]).unwrap();
    let (mut hit, mut miss, mut n) = (vec![], vec![], 0usize);
    for q in qs.lines() {
        let t = Instant::now();
        let r = c.lookup(&vec![q], LookupOptions::default()).expect("lookup");
        for x in &r {
            for e in x.entry.etymologies.iter() {
                for s in e.senses.iter() {
                    for d in s.definitions.iter() { n += format!("{:?}", d).len(); }
                }
            }
        }
        if r.is_empty() { miss.push(t.elapsed()) } else { hit.push(t.elapsed()) }
    }
    println!("  found {}: {}\n  not found {}: {}\n  definitions {} KB; {}", hit.len(), stats(hit), miss.len(), stats(miss), n / 1024, rss());
}
