package config



const (

	// Application
    serverAddress = ":8080"
    DATABASE_Path  = "/data/intel.db"

    // CISA KEV
    CISA_KEV_URL = "https://www.cisa.gov/sites/default/files/feeds/known_exploited_vulnerabilities.json"

    // NVD
    NVD_API_URL = "https://services.nvd.nist.gov/rest/json/cves/2.0"

    // mitre cve.org
    MITRE_CVE_URL = ""

    NVD_Results_Per_Page = 100

    // Collectors
    cisaCollectionInterval = 40 // minutes

    GitHubAPIURL = "https://api.github.com"
)



type ReleaseProject struct {
    Name   string
    Owner  string
    Repo   string
    Source string
}


// name, owner, repo
var ReleaseProjects = []ReleaseProject{
	// Browsers
    {
        Name:   "Firefox",
        Owner:  "mozilla-firefox",
        Repo:   "firefox",
        Source: "GitHub",
    },
    {
        Name:   "Brave",
        Owner:  "brave",
        Repo:   "brave-browser",
        Source: "GitHub",
    },
    {
        Name:   "Chromium",
        Owner:  "chromium",
        Repo:   "chromium",
        Source: "GitHub",
    },
    {
        Name:   "Tor Browser",
        Owner:  "TheTorProject",
        Repo:   "tor-browser",
        Source: "GitHub",
    },
    {
        Name:   "Ladybird Browser",
        Owner:  "LadybirdBrowser",
        Repo:   "ladybird",
        Source: "GitHub",
    },

    // Networking and cryptography
    {
        Name:   "OpenSSL",
        Owner:  "openssl",
        Repo:   "openssl",
        Source: "GitHub",
    },
    {
        Name:   "curl",
        Owner:  "curl",
        Repo:   "curl",
        Source: "GitHub",
    },
    {
        Name:   "OpenSSH",
        Owner:  "openssh",
        Repo:   "openssh-portable",
        Source: "GitHub",
    },
    {
        Name:   "WireGuard",
        Owner:  "WireGuard",
        Repo:   "wireguard-linux",
        Source: "GitHub",
    },
    {
        Name:   "OpenVPN",
        Owner:  "OpenVPN",
        Repo:   "openvpn",
        Source: "GitHub",
    },

    // Operating systems
    {
        Name:   "Linux Kernel",
        Owner:  "torvalds",
        Repo:   "linux",
        Source: "GitHub",
    },
    {
        Name:   "systemd",
        Owner:  "systemd",
        Repo:   "systemd",
        Source: "GitHub",
    },
    {
        Name:   "OpenZFS",
        Owner:  "openzfs",
        Repo:   "zfs",
        Source: "GitHub",
    },

    // Cybersecurity
    {
        Name:   "Suricata",
        Owner:  "OISF",
        Repo:   "suricata",
        Source: "GitHub",
    },
    {
        Name:   "Wireshark",
        Owner:  "wireshark",
        Repo:   "wireshark",
        Source: "GitHub",
    },
    {
        Name:   "Zeek",
        Owner:  "zeek",
        Repo:   "zeek",
        Source: "GitHub",
    },
    {
        Name:   "Wazuh",
        Owner:  "wazuh",
        Repo:   "wazuh",
        Source: "GitHub",
    },
    {
        Name:   "MISP",
        Owner:  "MISP",
        Repo:   "MISP",
        Source: "GitHub",
    },
    {
        Name:   "OpenCTI",
        Owner:  "OpenCTI-Platform",
        Repo:   "opencti",
        Source: "GitHub",
    },
    {
        Name:   "Nuclei",
        Owner:  "projectdiscovery",
        Repo:   "nuclei",
        Source: "GitHub",
    },
    {
        Name:   "Metasploit Framework",
        Owner:  "rapid7",
        Repo:   "metasploit-framework",
        Source: "GitHub",
    },


    // Others
    {
        Name:   "Minecraft Horizon (Rust)",
        Owner:  "horizon-rust",
        Repo:   "horizon",
        Source: "GitHub",
    },
}
