//! Embeds the schemas and the descriptors of the Protobuf messages, and
//! generates types for both.

mod types;

use std::{
    env,
    error::Error,
    fmt::Write,
    fs,
    path::{Path, PathBuf},
};

fn main() -> Result<(), Box<dyn Error>> {
    let package = PathBuf::from(env::var("CARGO_MANIFEST_DIR")?);
    let out = PathBuf::from(env::var("OUT_DIR")?);
    println!("cargo::rerun-if-changed=schemas");
    println!("cargo::rerun-if-changed=proto");

    let schemas = files(&package.join("schemas"), "json")?;
    let mut list = String::from("&[\n");
    let mut documents = Vec::new();
    for file in schemas {
        writeln!(list, "    include_str!({file:?}),")?;
        documents.push(serde_json::from_str(&fs::read_to_string(&file)?)?);
    }
    list.push(']');
    fs::write(out.join("schemas.rs"), list)?;

    let generated = types::generate(&documents)?;
    fs::write(out.join("types.rs"), generated.types)?;
    fs::write(out.join("round_trip.rs"), generated.round_trip)?;

    let proto = package.join("proto");
    let mut compiler = protox::Compiler::new([&proto])?;
    compiler.include_imports(true);
    compiler.open_files(files(&proto, "proto")?)?;
    fs::write(
        out.join("protocols.binpb"),
        compiler.encode_file_descriptor_set(),
    )?;
    let mut messages = prost_build::Config::new();
    messages.include_file("messages.rs");
    messages.compile_fds(compiler.file_descriptor_set())?;
    Ok(())
}

/// The files in `folder`, at any depth, whose names end in `kind`.
fn files(folder: &Path, kind: &str) -> Result<Vec<PathBuf>, Box<dyn Error>> {
    let mut found = Vec::new();
    for entry in fs::read_dir(folder)? {
        let path = entry?.path();
        if path.is_dir() {
            found.extend(files(&path, kind)?);
        } else if path.extension().is_some_and(|e| e == kind) {
            found.push(path);
        }
    }
    found.sort();
    Ok(found)
}
