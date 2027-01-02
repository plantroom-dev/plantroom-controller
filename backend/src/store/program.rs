use std::collections::BTreeMap;
use std::fs::{self, File};
use std::io::{self, Write};
use std::path::{Path, PathBuf};

use serde::{Deserialize, Serialize};

#[derive(Debug, Default, Serialize, Deserialize)]
pub struct Program {
    pub modules: BTreeMap<String, String>,
}

#[derive(Clone)]
pub struct ProgramStorage {
    path: PathBuf,
}

impl ProgramStorage {
    pub fn new(data_dir: &Path) -> ProgramStorage {
        ProgramStorage {
            path: data_dir.join("program.json"),
        }
    }

    pub fn load(&self) -> io::Result<Program> {
        match fs::read(&self.path) {
            Ok(data) => Ok(serde_json::from_slice(&data)?),
            Err(err) if err.kind() == io::ErrorKind::NotFound => Ok(Program::default()),
            Err(err) => Err(err),
        }
    }

    pub fn save(&self, program: &Program) -> io::Result<()> {
        if let Some(dir) = self.path.parent() {
            fs::create_dir_all(dir)?;
        }

        let temp_path = self.path.with_extension("tmp");
        let mut file = File::create(&temp_path)?;
        file.write_all(&serde_json::to_vec_pretty(program)?)?;
        file.sync_all()?;
        fs::rename(&temp_path, &self.path)
    }
}
