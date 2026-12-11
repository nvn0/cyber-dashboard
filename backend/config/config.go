package config



const (

	// Application
    serverAddress = ":8080"
    DATABASE_Path  = "/data/intel.db"

    // CISA KEV
    CISA_KEV_URL = "https://www.cisa.gov/sites/default/files/feeds/known_exploited_vulnerabilities.json"

    // NVD
    NVD_API_URL = "https://services.nvd.nist.gov/rest/json/cves/2.0"

    NVD_Results_Per_Page = 100

    // Collectors
    cisaCollectionInterval = 40 // minutes

)
