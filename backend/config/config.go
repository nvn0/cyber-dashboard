package config



const (

	// Application
    serverAddress = ":8080"
    databasePath  = "/data/threat-intel.db"

    // CISA KEV
    CISA_KEV_URL = "https://www.cisa.gov/sites/default/files/feeds/known_exploited_vulnerabilities.json"

    // NVD
    nvdAPIURL = "https://services.nvd.nist.gov/rest/json/cves/2.0"

    // Collectors
    cisaCollectionInterval = 40 // minutes

)
