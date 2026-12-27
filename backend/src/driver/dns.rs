//! DNS lookup with direct mDNS query
//!
//! mDNS lookup works on my Ubuntu machine with normal glibc builds but doesn't work with static musl builds. glibc can
//! use nss-mdns and Avahi, but musl only uses /etc/hosts and /etc/resolv.conf. I'm not sure I want to stick with musl
//! builds, but it would be really nice to ship completely dependency-free binaries. Not depending on a local Avahi
//! daemon also aligns with this goal.
//!
//! As of now, Plantroom OS doesn't have an Avahi daemon so it's really nice to have a built-in mDNS lookup in the
//! controller. If I'll have to add Avahi to the OS, then that might be another reason to go with glibc in the future,
//! since that would be a more robust mDNS lookup solution.
//!
//! BTW a critical use-case here is to work with Home Assistant deployments which use `homeassistant.local` hostname by
//! default. Whatever we choose, it's important to make HA integration as simple and easy as possible. Having a backup
//! solution for the name resolution might be worthwhile to keep in case Avahi isn't available for some reason.

use std::io;
use std::net::{IpAddr, Ipv4Addr};
use std::time::{Duration, Instant};

use log::debug;
use tokio::net::{UdpSocket, lookup_host};
use tokio::time::timeout;

const MULTICAST_ADDRESS: (Ipv4Addr, u16) = (Ipv4Addr::new(224, 0, 0, 251), 5353);
const ATTEMPTS: usize = 3;
const ATTEMPT_TIMEOUT: Duration = Duration::from_secs(1);
const MAX_PACKET_SIZE: usize = 9000;

const HEADER_SIZE: usize = 12;
const TYPE_A: u16 = 1;
const CLASS_IN: u16 = 1;

pub async fn resolve(host: &str) -> Option<Vec<IpAddr>> {
    // We start with the system lookup even for .local addresses to prioritize /etc/hosts over mDNS.
    let started_at = Instant::now();
    match lookup_host((host, 0)).await {
        Ok(addresses) => {
            let addresses: Vec<IpAddr> = addresses.map(|address| address.ip()).collect();
            debug!(
                "The system resolved '{host}' in {:.1?}: {addresses:?}",
                started_at.elapsed()
            );
            return Some(addresses);
        }
        Err(error) => debug!(
            "The system could not resolve '{host}' after {:.1?} ({error})",
            started_at.elapsed()
        ),
    }

    if !host
        .rsplit_once('.')
        .is_some_and(|(_, suffix)| suffix.eq_ignore_ascii_case("local"))
    {
        return None;
    }

    let started_at = Instant::now();
    match lookup_mdns(host).await {
        Ok(addresses) => {
            debug!(
                "Direct mDNS resolved '{host}' in {:.1?}: {addresses:?}",
                started_at.elapsed()
            );
            Some(addresses)
        }
        Err(error) => {
            debug!(
                "Direct mDNS could not resolve '{host}' after {:.1?} ({error})",
                started_at.elapsed()
            );
            None
        }
    }
}

async fn lookup_mdns(host: &str) -> io::Result<Vec<IpAddr>> {
    let query = build_query(host)?;
    let socket = UdpSocket::bind((Ipv4Addr::UNSPECIFIED, 0)).await?;
    for _ in 0..ATTEMPTS {
        socket.send_to(&query, MULTICAST_ADDRESS).await?;
        if let Ok(result) = timeout(ATTEMPT_TIMEOUT, receive(&socket, host)).await {
            return result;
        }
    }

    Err(io::Error::new(io::ErrorKind::TimedOut, "no answer"))
}

async fn receive(socket: &UdpSocket, host: &str) -> io::Result<Vec<IpAddr>> {
    let mut buffer = vec![0; MAX_PACKET_SIZE];
    loop {
        let (size, _) = socket.recv_from(&mut buffer).await?;
        if let Some(addresses) = find_addresses(&buffer[..size], host)
            && !addresses.is_empty()
        {
            return Ok(addresses);
        }
    }
}

fn build_query(host: &str) -> io::Result<Vec<u8>> {
    let mut query = vec![0; HEADER_SIZE];
    query[5] = 1;
    for label in host.split('.') {
        if label.is_empty() || label.len() > 63 {
            return Err(io::Error::new(
                io::ErrorKind::InvalidInput,
                "invalid hostname",
            ));
        }

        query.push(label.len() as u8);
        query.extend(label.as_bytes());
    }
    query.push(0);
    query.extend(TYPE_A.to_be_bytes());
    query.extend(CLASS_IN.to_be_bytes());
    Ok(query)
}

fn find_addresses(packet: &[u8], host: &str) -> Option<Vec<IpAddr>> {
    let questions = read_u16(packet, 4)?;
    let answers = read_u16(packet, 6)?;

    let mut position = HEADER_SIZE;
    for _ in 0..questions {
        let (_, end) = read_name(packet, position)?;
        position = end + 4;
    }

    let mut addresses = Vec::new();
    for _ in 0..answers {
        let (name, end) = read_name(packet, position)?;
        let record_type = read_u16(packet, end)?;
        let data_start = end + 10;
        let data_end = data_start + usize::from(read_u16(packet, end + 8)?);
        let data = packet.get(data_start..data_end)?;
        if record_type == TYPE_A && name.eq_ignore_ascii_case(host) {
            addresses.push(<[u8; 4]>::try_from(data).ok()?.into());
        }

        position = data_end;
    }

    Some(addresses)
}

fn read_name(packet: &[u8], start: usize) -> Option<(String, usize)> {
    let mut labels = Vec::new();
    let mut position = start;
    let mut segment_start = start;
    let mut end = None;
    loop {
        let length = usize::from(*packet.get(position)?);
        match length {
            0 => return Some((labels.join("."), end.unwrap_or(position + 1))),
            1..=63 => {
                let label = packet.get(position + 1..position + 1 + length)?;
                labels.push(String::from_utf8_lossy(label));
                position += 1 + length;
            }
            192.. => {
                let target = usize::from(read_u16(packet, position)? & 0x3fff);
                if target >= segment_start {
                    return None;
                }

                end.get_or_insert(position + 2);
                position = target;
                segment_start = target;
            }
            _ => return None,
        }
    }
}

fn read_u16(packet: &[u8], position: usize) -> Option<u16> {
    let bytes = packet.get(position..position + 2)?;
    Some(u16::from_be_bytes([bytes[0], bytes[1]]))
}
