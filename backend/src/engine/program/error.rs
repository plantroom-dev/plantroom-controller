use std::error::Error;
use std::fmt;

#[derive(Debug)]
pub struct ParserError {
    pub module: String,
    pub line: usize,
    pub col: usize,
    pub msg: String,
}

impl fmt::Display for ParserError {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        write!(
            f,
            "{}:{}:{}: {}",
            self.module, self.line, self.col, self.msg
        )
    }
}

impl Error for ParserError {}
