import { icons } from '@/constants/icons';
import type { FunctionalComponent } from 'vue';

export type ServiceIcon = { icon: FunctionalComponent; class: string };

const POSTGRES: ServiceIcon = { icon: icons.destination, class: 'text-[#4f8fe8] bg-[#4f8fe8]/18' };
const MYSQL: ServiceIcon = { icon: icons.destination, class: 'text-[#d98a2b] bg-[#d98a2b]/18' };
const MSSQL: ServiceIcon = { icon: icons.destination, class: 'text-[#3fa3c4] bg-[#3fa3c4]/18' };
const MONGO: ServiceIcon = { icon: icons.destination, class: 'text-[#4fa65b] bg-[#4fa65b]/18' };
const REDIS: ServiceIcon = { icon: icons.bolt, class: 'text-[#e0605a] bg-[#e0605a]/18' };
const WEB: ServiceIcon = { icon: icons.web, class: 'text-[#2fa37c] bg-[#2fa37c]/18' };
const SERVER: ServiceIcon = { icon: icons.bridge, class: 'text-[#8593a3] bg-[#8593a3]/18' };

const BY_PORT: Record<number, ServiceIcon> = {
	5432: POSTGRES,
	3306: MYSQL,
	1433: MSSQL,
	27017: MONGO,
	6379: REDIS,
	80: WEB,
	443: WEB,
	8080: WEB,
	8443: WEB,
};

/** Guesses the kind of service behind a tunnel from its remote port. */
export function serviceIcon(remotePort: number): ServiceIcon {
	return BY_PORT[remotePort] ?? SERVER;
}
