// Target Management System for HIVE Network Scanner
// Handles target input, validation, and storage for network scanning operations

export interface Target {
  id: string;
  name: string;
  type: 'ip' | 'domain' | 'mac' | 'email' | 'phone' | 'username' | 'url';
  target: string; // The actual target value
  port?: string;  // Port or port range (e.g., "80", "1-1000", "443,8443")
  categories: string[]; // Device categories: 'camera', 'tv', 'mobile', 'iot', 'desktop', 'laptop', 'server', 'router', 'printer', 'nas', 'smart-tv', 'game-console', 'medical-device', 'industrial-control'
  status: 'pending' | 'scanning' | 'completed' | 'failed' | 'vulnerable' | 'exploited';
  discoveredServices?: string[];
  openPorts?: number[];
  vulnerabilities?: Vulnerability[];
  lastScan?: string;
  createdAt: string;
  updatedAt: string;
}

export interface Vulnerability {
  id: string;
  cveId?: string;
  title: string;
  description: string;
  severity: 'critical' | 'high' | 'medium' | 'low' | 'info';
  cvssScore?: number;
  exploitAvailable: boolean;
  exploitUrl?: string;
  affectedService: string;
  affectedPort: number;
  fixAvailable: boolean;
  fixDescription?: string;
  detectedAt: string;
}

export interface ScanConfig {
  targetId: string;
  targetType: 'ip' | 'domain' | 'mac' | 'email' | 'phone' | 'username' | 'url';
  target: string;
  categories: string[];
  scanType: 'quick' | 'full' | 'deep' | 'stealth' | 'aggressive';
  portRange?: string;
  serviceDetection: boolean;
  osDetection: boolean;
  vulnerabilityScan: boolean;
  exploitAttempt: boolean;
  concurrency: number;
  timeout: number;
}

export interface ScanResult {
  targetId: string;
  target: string;
  targetType: string;
  status: 'completed' | 'failed' | 'partial';
  scanTime: number; // milliseconds
  openPorts: number[];
  services: ServiceInfo[];
  vulnerabilities: Vulnerability[];
  devices: DeviceInfo[];
  osFingerprint?: string;
  recommendations: string[];
}

export interface ServiceInfo {
  port: number;
  protocol: 'tcp' | 'udp';
  service: string;
  version?: string;
  product?: string;
  banner?: string;
  ssl?: boolean;
  vulnerabilities?: Vulnerability[];
}

export interface DeviceInfo {
  type: 'camera' | 'tv' | 'mobile' | 'iot' | 'desktop' | 'laptop' | 'server' | 'router' | 'printer' | 'nas' | 'smart-tv' | 'game-console' | 'medical-device' | 'industrial-control' | 'unknown';
  name: string;
  manufacturer?: string;
  model?: string;
  firmwareVersion?: string;
  confidence: number; // 0-100
  evidence: string[];
}

// Category-specific port mappings
export const CATEGORY_PORTS: Record<string, number[]> = {
  camera: [80, 443, 554, 8080, 8081, 5000, 5544, 8000, 8899, 1935],
  tv: [80, 443, 8080, 8081, 554, 1935, 5000, 9000],
  mobile: [22, 80, 443, 554, 5000, 8080, 8081],
  iot: [80, 443, 554, 8080, 8081, 5000, 1883, 5683],
  desktop: [22, 25, 80, 443, 445, 3389, 5900, 8080, 8443],
  laptop: [22, 25, 80, 443, 445, 3389, 5900, 8080, 8443],
  server: [21, 22, 25, 53, 80, 110, 143, 443, 445, 993, 995, 3389, 3306, 5432, 6379, 8080, 8443, 9200],
  router: [22, 23, 80, 443, 8080, 8443, 554, 5000],
  printer: [80, 443, 631, 515, 9100],
  nas: [80, 443, 5000, 5001, 8080, 8081],
  'smart-tv': [80, 443, 554, 8080, 8081, 5000, 1935],
  'game-console': [80, 443, 3074, 3478, 3479, 5000, 8080],
  'medical-device': [80, 443, 554, 5000, 8080, 8081],
  'industrial-control': [502, 102, 44818, 47808, 20000, 4840],
};

// Service fingerprint patterns
export const SERVICE_FINGERPRINTS: Record<string, { pattern: RegExp; service: string }> = [
  { pattern: /HTTP\/1\.[01] 200 OK/i, service: 'HTTP' },
  { pattern: /HTTP\/1\.[01] 401 Unauthorized/i, service: 'HTTP' },
  { pattern: /SSH-([\d.]+)/i, service: 'SSH' },
  { pattern: /FTP/i, service: 'FTP' },
  { pattern: /SMB/i, service: 'SMB' },
  { pattern: /RDP/i, service: 'RDP' },
  { pattern: /RTSP/i, service: 'RTSP' },
  { pattern: /ONVIF/i, service: 'ONVIF' },
  { pattern: /Telnet/i, service: 'Telnet' },
  { pattern: /MySQL/i, service: 'MySQL' },
  { pattern: /PostgreSQL/i, service: 'PostgreSQL' },
  { pattern: /Redis/i, service: 'Redis' },
  { pattern: /MongoDB/i, service: 'MongoDB' },
  { pattern: /Elasticsearch/i, service: 'Elasticsearch' },
  { pattern: /Docker/i, service: 'Docker' },
  { pattern: /Kubernetes/i, service: 'Kubernetes' },
  { pattern: /Presto/i, service: 'Presto'},
];

// Device type detection based on ports and service banners
export function detectDeviceType(
  openPorts: number[],
  services: ServiceInfo[],
  banners: string[] = []
): DeviceInfo[] {
  const servicesStr = services.map(s => `${s.service} ${s.product || ''} ${s.version || ''} ${s.banner || ''}`).join(' ').toLowerCase();
  const allText = [...banners, servicesStr].join(' ').toLowerCase();

  const detected: DeviceInfo[] = [];

  // Camera detection
  if (openPorts.some(p => [554, 8080, 8081, 5000, 8899].includes(p)) ||
      allText.includes('rtsp') || allText.includes('onvif') || allText.includes('ip camera') ||
      allText.includes('hikvision') || allText.includes('dahua') || allText.includes('axis') ||
      allText.includes('axis communications') || allText.includes('bosch') || allText.includes('panasonic')) {
    detected.push({
      type: 'camera',
      name: 'IP Camera',
      confidence: 85,
      evidence: ['RTSP port detected', 'ONVIF protocol detected', 'Camera vendor signatures found']
    });
  }

  // Smart TV detection
  if (openPorts.some(p => [8080, 8081, 554, 1935, 5000].includes(p)) ||
      allText.includes('smart tv') || allText.includes('samsung') || allText.includes('lg') ||
      allText.includes('sony') || allText.includes('panasonic') || allText.includes('tcl') ||
      allText.includes('roku') || allText.includes('chromecast') || allText.includes('webos') ||
      allText.includes('tizen') || allText.includes('android tv')) {
    detected.push({
      type: 'smart-tv',
      name: 'Smart TV',
      confidence: 80,
      evidence: ['Streaming ports detected', 'Smart TV platform detected', 'Streaming protocol detected']
    });
  }

  // IoT device detection
  if (openPorts.some(p => [1883, 5683, 5000, 8080, 8081].includes(p)) ||
      allText.includes('iot') || allText.includes('smart home') || allText.includes('home automation') ||
      allText.includes('zigbee') || allText.includes('z-wave') || allText.includes('mqtt') ||
      allText.includes('esphome') || allText.includes('tuya') || allText.includes('xiaomi') ||
      allText.includes('philips hue') || allText.includes('philips') || allText.includes('nest') ||
      allText.includes('ring') || allText.includes('arlo') || allText.includes('ecobee')) {
    detected.push({
      type: 'iot',
      name: 'IoT Device',
      confidence: 85,
      evidence: ['IoT protocol detected', 'Smart home device detected', 'IoT platform signatures found']
    });
  }

  // Router detection
  if (openPorts.some(p => [22, 23, 80, 443, 8080, 8443].includes(p)) ||
      allText.includes('router') || allText.includes('gateway') || allText.includes('modem') ||
      allText.includes('netgear') || allText.includes('linksys') || allText.includes('tp-link') ||
      allText.includes('asus') || allText.includes('d-link') || allText.includes('belkin') ||
      allText.includes('ubiquiti') || allText.includes('mikrotik') || allText.includes('pfSense') ||
      allText.includes('opnsense')) {
    detected.push({
      type: 'router',
      name: 'Router/Gateway',
      confidence: 85,
      evidence: ['Router ports detected', 'Router vendor signatures found', 'Gateway device detected']
    });
  }

  // Printer detection
  if (openPorts.some(p => [631, 515, 9100].includes(p)) ||
      allText.includes('printer') || allText.includes('printer') || allText.includes('hp') ||
      allText.includes('canon') || allText.includes('epson') || allText.includes('brother') ||
      allText.includes('xerox') || allText.includes('kyocera') || allText.includes('ricoh')) {
    detected.push({
      type: 'printer',
      name: 'Network Printer',
      confidence: 85,
      evidence: ['Printer ports detected', 'Printer vendor signatures found', 'Printing protocol detected']
    });
  }

  // NAS detection
  if (openPorts.some(p => [5000, 5001, 8080, 8081].includes(p)) ||
      allText.includes('nas') || allText.includes('nas') || allText.includes('synology') ||
      allText.includes('qnap') || allText.includes('wd my cloud') || allText.includes('drobo') ||
      allText.includes('netgear ready nas') || allText.includes('terra master') ||
      allText.includes('ufus') || allText.includes('openmediavault')) {
    detected.push({
      type: 'nas',
      name: 'Network Attached Storage',
      confidence: 85,
      evidence: ['NAS ports detected', 'NAS vendor signatures found', 'Storage protocol detected']
    });
  }

  // Game console detection
  if (openPorts.some(p => [3074, 3478, 3479, 5000].includes(p)) ||
      allText.includes('playstation') || allText.includes('xbox') || allText.includes('nintendo') ||
      allText.includes('switch') || allText.includes('steam deck') || allText.includes('oculus') ||
      allText.includes('meta quest')) {
    detected.push({
      type: 'game-console',
      name: 'Game Console',
      confidence: 85,
      evidence: ['Gaming ports detected', 'Game console signatures found', 'Gaming platform detected']
    });
  }

  // Medical device detection
  if (openPorts.some(p => [80, 443, 554, 5000, 8080, 8081].includes(p)) ||
      allText.includes('medical') || allText.includes('pacs') || allText.includes('dicom') ||
      allText.includes('hl7') || allText.includes('medical device') || allText.includes('patient monitor') ||
      allText.includes('infusion pump') || allText.includes('ventilator') || allText.includes('defibrillator') ||
      allText.includes('pacemaker')) {
    detected.push({
      type: 'medical-device',
      name: 'Medical Device',
      confidence: 90,
      evidence: ['Medical device ports detected', 'Medical protocol detected', 'Medical device signatures found']
    });
  }

  // Industrial control detection
  if (openPorts.some(p => [502, 102, 44818, 47808, 20000, 4840].includes(p)) ||
      allText.includes('modbus') || allText.includes('opc ua') || allText.includes('profinet') ||
      allText.includes('ethernet/ip') || allText.includes('canopen') || allText.includes('canopen') ||
      allText.includes('plc') || allText.includes('scada') || allText.includes('siemens') ||
      allText.includes('schneider') || allText.includes('rockwell') || allText.includes('omron') ||
      allText.includes('mitsubishi') || allText.includes('yaskawa')) {
    detected.push({
      type: 'industrial-control',
      name: 'Industrial Control System',
      confidence: 90,
      evidence: ['Industrial protocol detected', 'PLC/SCADA signatures found', 'ICS device detected']
    });
  }

  // Desktop detection
  if (openPorts.some(p => [3389, 5900, 5901, 5902, 22, 445].includes(p)) ||
      allText.includes('windows') || allText.includes('macos') || allText.includes('linux') ||
      allText.includes('desktop') || allText.includes('workstation') || allText.includes('personal computer')) {
    detected.push({
      type: 'desktop',
      name: 'Desktop Computer',
      confidence: 80,
      evidence: ['Desktop ports detected', 'Desktop OS signatures found', 'Desktop platform detected']
    });
  }

  // Laptop detection
  if (openPorts.some(p => [3389, 5900, 5901, 5902, 22, 445, 631, 630].includes(p)) ||
      allText.includes('laptop') || allText.includes('notebook') || allText.includes('macbook') ||
      allText.includes('thinkpad') || allText.includes('dell') || allText.includes('hp') ||
      allText.includes('asus') || allText.includes('acer') || allText.includes('msi')) {
    detected.push({
      type: 'laptop',
      name: 'Laptop Computer',
      confidence: 80,
      evidence: ['Laptop ports detected', 'Laptop signatures found', 'Laptop platform detected']
    });
  }

  // Server detection
  if (openPorts.some(p => [22, 25, 53, 80, 110, 143, 443, 445, 993, 995, 3389, 3306, 5432, 6379, 8080, 8443, 9200].includes(p)) ||
      allText.includes('server') || allText.includes('server') || allText.includes('apache') ||
      allText.includes('nginx') || allText.includes('iis') || allText.includes('mysql') ||
      allText.includes('postgresql') || allText.includes('mongodb') || allText.includes('redis') ||
      allText.includes('elasticsearch') || allText.includes('docker') || allText.includes('kubernetes') ||
      allText.includes('vmware') || allText.includes('esxi') || allText.includes('hyper-v')) {
    detected.push({
      type: 'server',
      name: 'Server',
      confidence: 85,
      evidence: ['Server ports detected', 'Server software signatures found', 'Server platform detected']
    });
  }

  // If nothing detected, mark as unknown
  if (detected.length === 0) {
    detected.push({
      type: 'unknown',
      name: 'Unknown Device',
      confidence: 50,
      evidence: ['Unknown device type', 'Limited fingerprint data available']
    });
  }

  return detected;
}

// Validate target input
export function validateTarget(target: string, type: string): { valid: boolean; error?: string; normalized?: string } {
  switch (type) {
    case 'ip':
      // IPv4 validation
      const ipv4Regex = /^(\d{1,3}\.){3}\d{1,3}$/;
      if (ipv4Regex.test(target)) {
        const parts = target.split('.').map(Number);
        if (parts.every(p => p >= 0 && p <= 255)) {
          return { valid: true, normalized: target };
        }
      }
      // IPv6 validation
      const ipv6Regex = /^([0-9a-fA-F]{1,4}:){7}[0-9a-fA-F]{1,4}$/;
      if (ipv6Regex.test(target)) {
        return { valid: true, normalized: target };
      }
      return { valid: false, error: 'Invalid IP address format' };

    case 'domain':
      const domainRegex = /^([a-zA-Z0-9]([a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?\.)+[a-zA-Z]{2,}$/;
      if (domainRegex.test(target)) {
        return { valid: true, normalized: target.toLowerCase() };
      }
      return { valid: false, error: 'Invalid domain format' };

    case 'mac':
      const macRegex = /^([0-9A-Fa-f]{2}[:-]){5}[0-9A-Fa-f]{2}$/;
      if (macRegex.test(target)) {
        return { valid: true, normalized: target.toUpperCase() };
      }
      return { valid: false, error: 'Invalid MAC address format' };

    case 'email':
      const emailRegex = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
      if (emailRegex.test(target)) {
        return { valid: true, normalized: target.toLowerCase() };
      }
      return { valid: false, error: 'Invalid email format' };

    case 'phone':
      const phoneRegex = /^\+?[1-9]\d{1,14}$/;
      if (phoneRegex.test(target.replace(/\s/g, ''))) {
        return { valid: true, normalized: target.replace(/\s/g, '') };
      }
      return { valid: false, error: 'Invalid phone number format' };

    case 'username':
      const usernameRegex = /^[a-zA-Z0-9._-]{3,30}$/;
      if (usernameRegex.test(target)) {
        return { valid: true, normalized: target };
      }
      return { valid: false, error: 'Invalid username format' };

    case 'url':
      try {
        const url = new URL(target);
        if (url.protocol === 'http:' || url.protocol === 'https:') {
          return { valid: true, normalized: target };
        }
      } catch {}
      return { valid: false, error: 'Invalid URL format' };

    default:
      return { valid: false, error: 'Unknown target type' };
  }
}
