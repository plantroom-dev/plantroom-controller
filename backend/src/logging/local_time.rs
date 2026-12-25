//! We're logging everything using the system's clock so they will make sense when the user compares the timestamps
//! with other logs. In the future we might have a configuration to control what the UI uses or how local-time based
//! components will work, but even then we should still use the system clock for logging.

use std::fmt::{Display, Formatter, Result};

pub struct LocalTime {
    pub year: u32,
    pub month: u32,
    pub day: u32,
    pub hour: u32,
    pub minute: u32,
    pub second: u32,
    pub millisecond: u32,
}

#[cfg(unix)]
impl LocalTime {
    pub fn now() -> LocalTime {
        let elapsed = std::time::SystemTime::now()
            .duration_since(std::time::UNIX_EPOCH)
            .unwrap_or_default();
        let seconds = elapsed.as_secs() as _;

        let tm = unsafe {
            let mut tm: libc::tm = std::mem::zeroed();
            libc::localtime_r(&seconds, &mut tm);
            tm
        };
        LocalTime {
            year: (tm.tm_year + 1900) as u32,
            month: (tm.tm_mon + 1) as u32,
            day: tm.tm_mday as u32,
            hour: tm.tm_hour as u32,
            minute: tm.tm_min as u32,
            second: tm.tm_sec as u32,
            millisecond: elapsed.subsec_millis(),
        }
    }

    pub fn month_name(&self) -> &'static str {
        const NAMES: [&str; 12] = [
            "Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec",
        ];
        NAMES[self.month as usize - 1]
    }
}

#[cfg(windows)]
impl LocalTime {
    pub fn now() -> LocalTime {
        #[link(name = "kernel32")]
        unsafe extern "system" {
            fn GetLocalTime(time: *mut [u16; 8]);
        }

        let time = unsafe {
            let mut time = [0; 8];
            GetLocalTime(&mut time);
            time
        };
        LocalTime {
            year: time[0].into(),
            month: time[1].into(),
            day: time[3].into(),
            hour: time[4].into(),
            minute: time[5].into(),
            second: time[6].into(),
            millisecond: time[7].into(),
        }
    }
}

impl Display for LocalTime {
    fn fmt(&self, f: &mut Formatter) -> Result {
        write!(
            f,
            "{:04}-{:02}-{:02} {:02}:{:02}:{:02}.{:03}",
            self.year, self.month, self.day, self.hour, self.minute, self.second, self.millisecond
        )
    }
}
