import type { ConnectionProfile } from '@/types/domain';

/** Final target of the tunnel as `host:port` (what the detail panel shows after the arrow). */
export function destinationOf(profile: ConnectionProfile): string {
	if (profile.remoteHost) return `${profile.remoteHost}:${profile.remotePort}`;
	const fallbackHost = profile.type === 'ssh' ? 'localhost' : profile.instanceId;
	return `${fallbackHost}:${profile.remotePort}`;
}

/** First 12 chars of the host + `***` + `:port`, so lists can be shown without leaking the full endpoint. */
export function maskDestination(profile: ConnectionProfile): string {
	const full = destinationOf(profile);
	const i = full.lastIndexOf(':');
	const host = i > 0 ? full.slice(0, i) : full;
	return `${host.slice(0, 12)}***${i > 0 ? full.slice(i) : ''}`;
}
