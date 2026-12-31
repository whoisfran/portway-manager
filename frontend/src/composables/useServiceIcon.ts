import { icons } from '@/constants/icons';
import type { FunctionalComponent } from 'vue';

export type ServiceIcon = { icon: FunctionalComponent; class: string; label: string };

// Literal class names so Tailwind picks them up.
const BLUE = 'text-[#4f8fe8] bg-[#4f8fe8]/18';
const ORANGE = 'text-[#d98a2b] bg-[#d98a2b]/18';
const CYAN = 'text-[#3fa3c4] bg-[#3fa3c4]/18';
const GREEN = 'text-[#4fa65b] bg-[#4fa65b]/18';
const RED = 'text-[#e0605a] bg-[#e0605a]/18';
const TEAL = 'text-[#2fa37c] bg-[#2fa37c]/18';
const GOLD = 'text-[#b8901f] bg-[#b8901f]/18';
const PINK = 'text-[#d9608f] bg-[#d9608f]/18';
const GRAY = 'text-[#8593a3] bg-[#8593a3]/18';

const SERVICES: [ports: number[], label: string, icon: FunctionalComponent, tint: string][] = [
	[[5432, 5433], 'PostgreSQL', icons.destination, BLUE],
	[[3306, 33060], 'MySQL', icons.brandMysql, ORANGE],
	[[1433], 'SQL Server', icons.destination, CYAN],
	[[1521], 'Oracle', icons.destination, RED],
	[[27017, 27018, 27019], 'MongoDB', icons.brandMongodb, GREEN],
	[[6379, 6380], 'Redis', icons.bolt, RED],
	[[11211], 'Memcached', icons.bolt, TEAL],
	[[9042], 'Cassandra', icons.destination, CYAN],
	[[7474, 7687], 'Neo4j', icons.topology, BLUE],
	[[8123], 'ClickHouse', icons.chartBar, GOLD],
	[[8086], 'InfluxDB', icons.chartLine, PINK],
	[[9090], 'Prometheus', icons.chartLine, ORANGE],
	[[3100], 'Loki', icons.chartLine, GOLD],
	[[9200, 9300], 'Elasticsearch', icons.listSearch, TEAL],
	[[5601], 'Kibana', icons.listSearch, PINK],
	[[5671, 5672, 15672], 'RabbitMQ', icons.messages, ORANGE],
	[[9092], 'Kafka', icons.messages, GRAY],
	[[4222], 'NATS', icons.messages, GREEN],
	[[1883, 8883], 'MQTT', icons.messages, PINK],
	[[22], 'SSH', icons.terminal, GRAY],
	[[23], 'Telnet', icons.terminal, GRAY],
	[[5985, 5986], 'WinRM', icons.terminal, BLUE],
	[[3389], 'RDP', icons.local, BLUE],
	[[5900], 'VNC', icons.local, TEAL],
	[[21], 'FTP', icons.folder, GOLD],
	[[445], 'SMB', icons.folder, BLUE],
	[[2049], 'NFS', icons.folder, CYAN],
	[[25, 465, 587], 'SMTP', icons.mail, PINK],
	[[110, 995], 'POP3', icons.mail, PINK],
	[[143, 993], 'IMAP', icons.mail, PINK],
	[[53], 'DNS', icons.route, CYAN],
	[[389, 636], 'LDAP', icons.users, GOLD],
	[[88], 'Kerberos', icons.key, GOLD],
	[[8200], 'Vault', icons.key, GRAY],
	[[2375, 2376], 'Docker', icons.brandDocker, BLUE],
	[[6443, 10250], 'Kubernetes', icons.steeringWheel, BLUE],
	[[2379], 'etcd', icons.stack, CYAN],
	[[8500], 'Consul', icons.stack, RED],
	[[50051], 'gRPC', icons.api, TEAL],
	[[80, 443, 3000, 4200, 5000, 5173, 8000, 8080, 8081, 8443, 8888], 'Web', icons.web, TEAL],
];

const SERVER: ServiceIcon = { icon: icons.bridge, class: GRAY, label: 'Servicio' };

const BY_PORT = new Map<number, ServiceIcon>(
	SERVICES.flatMap(([ports, label, icon, tint]) => ports.map((port) => [port, { icon, label, class: tint }] as const)),
);

/** Guesses the kind of service behind a tunnel from its remote port. */
export function serviceIcon(remotePort: number): ServiceIcon {
	return BY_PORT.get(remotePort) ?? SERVER;
}
