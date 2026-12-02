use std::fs::read_to_string;

fn main() {
    // snippet from https://doc.rust-lang.org/rust-by-example/std_misc/file/read_lines.html
    let input: Vec<String> = read_to_string("input.txt")
        .unwrap()
        .lines()
        .map(String::from)
        .collect();

    println!("{}", input[0]);
}

fn solve() {}
