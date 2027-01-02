#![allow(dead_code)]

use std::collections::HashMap;
use std::sync::{Arc, Mutex, MutexGuard};
use std::time::{Duration, SystemTime, UNIX_EPOCH};

use log::{error, trace};
use tokio::sync::{broadcast, mpsc, watch};
use tokio::time::sleep;

use super::model::Value;
use super::runtime::Runtime;

const INPUT_CAPACITY: usize = 16;
const CHANGES_CAPACITY: usize = 64;
const MAX_STEPS: usize = 1000;
const UNSETTLED_DELAY: i64 = 100;

#[derive(Clone, PartialEq, Debug)]
pub enum SubmitError {
    UnknownPath(String),
    Stopped,
}

pub struct Runner {
    runtime: Arc<Mutex<Runtime>>,
    replaced: watch::Receiver<()>,
    inputs: mpsc::Receiver<HashMap<String, Value>>,
    changes: broadcast::Sender<Arc<HashMap<String, Value>>>,
}

#[derive(Clone)]
pub struct RunnerHandle {
    runtime: Arc<Mutex<Runtime>>,
    replaced: watch::Sender<()>,
    inputs: mpsc::Sender<HashMap<String, Value>>,
    changes: broadcast::Sender<Arc<HashMap<String, Value>>>,
}

impl Runner {
    pub fn new(runtime: Runtime) -> (Runner, RunnerHandle) {
        let runtime = Arc::new(Mutex::new(runtime));
        let (replaced_sender, replaced_receiver) = watch::channel(());
        let (input_sender, input_receiver) = mpsc::channel(INPUT_CAPACITY);
        let (changes, _) = broadcast::channel(CHANGES_CAPACITY);

        let runner = Runner {
            runtime: runtime.clone(),
            replaced: replaced_receiver,
            inputs: input_receiver,
            changes: changes.clone(),
        };
        let handle = RunnerHandle {
            runtime,
            replaced: replaced_sender,
            inputs: input_sender,
            changes,
        };
        (runner, handle)
    }

    pub async fn run(mut self) {
        let mut now = unix_millis();
        let mut due = now;
        let mut input = None;
        loop {
            due = self.update(due, now, input.take());

            let wait = Duration::from_millis(due.saturating_sub(unix_millis()).max(0) as u64);
            tokio::select! {
                Some(values) = self.inputs.recv() => input = Some(values),
                Ok(()) = self.replaced.changed() => due = unix_millis(),
                _ = sleep(wait), if due != i64::MAX => {}
                else => return,
            }

            // It's completely normal to be late by 1 ms here and there, but it might indicate that we're overloaded and
            // we can't keep up with the updates. Either way we want to work with the due timestamp to keep the
            // simulation deterministic. We were supposed to be here at the due timestamp and we act like that's the
            // case. The next delays will hopefully compensate.
            // TODO: If we lag more than a certain threshold, jump to the current time and persist the time jump so it
            // can be replayed. This is the only way to handle lagging and keep the simulation deterministic.
            now = unix_millis().min(due);
        }
    }

    fn update(&self, mut due: i64, now: i64, input: Option<HashMap<String, Value>>) -> i64 {
        let mut runtime = lock(&self.runtime);
        let mut changes = HashMap::new();

        if now >= due {
            trace!("Scheduled update at {now}:");
            due = settle(&mut runtime, now, &mut changes);
        }

        if let Some(input) = input {
            trace!("Input at {now}:");
            for (path, value) in &input {
                trace!("  {path} = {value:?}");
            }

            let input = input.iter().map(|(p, v)| (p.as_str(), v.clone())).collect();
            let (changed, errors) = runtime.apply(now, &mut changes, input);
            for error in errors {
                error!("Runtime error: {error:?}");
            }

            if changed {
                due = settle(&mut runtime, now, &mut changes);
            }
        }

        if !changes.is_empty() {
            let _ = self.changes.send(Arc::new(changes));
        }

        if due != i64::MAX {
            trace!("  Next update due in {} ms", due - now);
        }

        due
    }
}

impl RunnerHandle {
    pub async fn submit(&self, values: HashMap<String, Value>) -> Result<(), SubmitError> {
        {
            let runtime = lock(&self.runtime);
            if let Some(path) = values.keys().find(|path| runtime.schema(path).is_none()) {
                return Err(SubmitError::UnknownPath(path.clone()));
            }
        }

        self.inputs
            .send(values)
            .await
            .map_err(|_| SubmitError::Stopped)
    }

    pub fn replace(&self, runtime: Runtime) {
        let mut current = lock(&self.runtime);
        *current = runtime;
        self.replaced.send_replace(());
    }

    pub fn watch_replaced(&self) -> watch::Receiver<()> {
        self.replaced.subscribe()
    }

    pub fn read<T>(&self, f: impl FnOnce(&Runtime) -> T) -> T {
        f(&lock(&self.runtime))
    }

    pub fn subscribe<T>(
        &self,
        f: impl FnOnce(&Runtime) -> T,
    ) -> (T, broadcast::Receiver<Arc<HashMap<String, Value>>>) {
        let runtime = lock(&self.runtime);
        (f(&runtime), self.changes.subscribe())
    }
}

fn lock(runtime: &Mutex<Runtime>) -> MutexGuard<'_, Runtime> {
    runtime.lock().expect("the runtime panicked")
}

fn settle(runtime: &mut Runtime, now: i64, changes: &mut HashMap<String, Value>) -> i64 {
    for _ in 0..MAX_STEPS {
        let mut step_changes = HashMap::new();
        let (due, errors) = runtime.step(now, &mut step_changes);
        for error in errors {
            error!("Runtime error: {error:?}");
        }

        if !step_changes.is_empty() {
            trace!("  Step:");
            for (path, value) in step_changes {
                trace!("    {path} = {value:?}");
                changes.insert(path, value);
            }
        }

        if due > now {
            return due;
        }
    }

    error!("Runtime error: The program did not settle in {MAX_STEPS} steps.");
    now + UNSETTLED_DELAY
}

fn unix_millis() -> i64 {
    SystemTime::now()
        .duration_since(UNIX_EPOCH)
        .map_or(0, |elapsed| elapsed.as_millis() as i64)
}
