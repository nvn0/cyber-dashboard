
<script>
    import Releases from './Releases.svelte';
    import { onMount } from 'svelte';
    import './style.css';

    let page = $state('overview');



    let overview = $state({
        vulnerabilities: 0,
        exploited: 0,
        news: 0,
        releases: 0
    });

    let vulnerabilities = $state([]);
    let sources = $state([]);

    let search = $state('');
    let searchTimer;
    let searching = $state(false);
    let exploitedOnly = $state(false);

    let loading = $state(true);
    let error = $state('');
    let lastUpdated = $state(null);

    async function fetchJSON(url) {
        const response = await fetch(url);
        const body = await response.text();

        if (!response.ok) {
            throw new Error(
                `${url}: HTTP ${response.status} - ${body}`
            );
        }

        if (!body.trim()) {
            throw new Error(`${url}: empty response body`);
        }

        try {
            return JSON.parse(body);
        } catch (err) {
            throw new Error(
                `${url}: invalid JSON response: ${body.slice(0, 200)}`
            );
        }
    }

    async function refresh() {
        try {
            const [stats, vulns, sourceList] = await Promise.all([
                fetchJSON('/api/overview'),
                fetchJSON('/api/vulnerabilities?limit=100'),
                fetchJSON('/api/sources')
            ]);

            overview = stats;
            vulnerabilities = vulns;
            sources = sourceList;

            error = '';
            lastUpdated = new Date();
        } catch (err) {
            error = err.message;
        } finally {
            loading = false;
        }
    }

    let filteredVulnerabilities = $derived(
        vulnerabilities.filter(v => {
            const term = search.toLowerCase();

            const matchesSearch =
                !term ||
                v.cveId.toLowerCase().includes(term) ||
                v.description.toLowerCase().includes(term) ||
                v.vendor.toLowerCase().includes(term) ||
                v.product.toLowerCase().includes(term);

            const matchesExploited =
                !exploitedOnly || v.exploited;

            return matchesSearch && matchesExploited;
        })
    );

    function formatDate(value) {
        if (!value) return '—';

        return new Date(value).toLocaleString('pt-PT', {
            dateStyle: 'medium'
        });
    }

    function severityClass(severity) {
        return (severity || 'unknown').toLowerCase();
    }

    onMount(() => {
        refresh();

        const interval = setInterval(refresh, 2 * 60 * 60 * 1000);

        return () => clearInterval(interval);
    });

    async function searchVulnerabilities() {
        const params = new URLSearchParams({
            limit: "100"
        });

        if (search.trim()) {
            params.set("search", search.trim());
        }

        vulnerabilities = await fetchJSON(
            `/api/vulnerabilities?${params.toString()}`
        );
    }

    function handleSearch() {
        clearTimeout(searchTimer);

        searchTimer = setTimeout(() => {
            searchVulnerabilities().catch(console.error);
        }, 300);
    }
</script>

<svelte:head>
    <title>Pulse — Threat Intelligence</title>
    <meta
        name="description"
        content="Cyber Threat Intelligence Dashboard"
    />
</svelte:head>

<div class="layout">
    <aside class="sidebar">
        <div class="brand">
            <div class="brand-icon">CTI</div>
            <div>
                <strong>CYBER</strong>
                <span>THREAT INTEL</span>
            </div>
        </div>

        <div class="nav-label">WORKSPACE</div>

        <nav>
            <button
                class:active={page === 'overview'}
                onclick={() => page = 'overview'}
            >
                <span>▦</span> Overview
            </button>

            <button
                class:active={page === 'vulnerabilities'}
                onclick={() => page = 'vulnerabilities'}
            >
                <span>◈</span> Vulnerabilities
            </button>

            <button
                class:active={page === 'releases'}
                onclick={() => page = 'releases'}
            >
                <span>↻</span> Releases
            </button>

            <button
                class:active={page === 'sources'}
                onclick={() => page = 'sources'}
            >
                <span>⌘</span> Data Sources
            </button>

        </nav>

        <div class="sidebar-bottom">
            <div class="connection">
                <span class="online-dot"></span>
                Backend connection
            </div>
            <small>Pulse Threat Intel v0.1</small>
        </div>
    </aside>

    <main>
        <header class="topbar">
            <div>
                <div class="breadcrumb">WORKSPACE / PULSE</div>
                <h1>
                    {#if page === 'overview'}
                        Overview
                    {:else if page === 'vulnerabilities'}
                        Vulnerabilities
                    {:else if page === 'releases'}
                        Releases
                    {:else}
                        Data Sources
                    {/if}
                </h1>
            </div>

            <div class="topbar-right">
                <div class="live-status">
                    <span class="online-dot"></span>
                    Live monitoring
                </div>

                <button class="refresh-button" onclick={refresh}>
                    ↻ Refresh
                </button>
            </div>
        </header>

        {#if error}
            <div class="error-banner">
                <strong>API connection error:</strong> {error}
            </div>
        {/if}

        {#if page === 'overview'}
            <section class="content">
                <div class="welcome">
                    <div>
                        <h2>Threat Intelligence Overview</h2>
                        <p>
                            Monitor vulnerabilities and security intelligence
                            from your aggregated sources.
                        </p>
                    </div>

                    <div class="updated">
                        <span class="online-dot"></span>
                        {lastUpdated
                            ? `Updated ${lastUpdated.toLocaleTimeString('pt-PT')}`
                            : 'Waiting for data'}
                    </div>
                </div>

                <div class="stats-grid">
                    <div class="stat-card">
                        <div class="stat-label">TOTAL VULNERABILITIES</div>
                        <div class="stat-value">
                            {overview.vulnerabilities}
                        </div>
                        <div class="stat-footer">Stored in database</div>
                    </div>

                    <div class="stat-card danger-card">
                        <div class="stat-label">KNOWN EXPLOITED</div>
                        <div class="stat-value">
                            {overview.exploited}
                        </div>
                        <div class="stat-footer">CISA KEV entries</div>
                    </div>

                    <div class="stat-card">
                        <div class="stat-label">SECURITY NEWS</div>
                        <div class="stat-value">{overview.news}</div>
                        <div class="stat-footer">Collected articles</div>
                    </div>

                    <div class="stat-card">
                        <div class="stat-label">SOFTWARE RELEASES</div>
                        <div class="stat-value">{overview.releases}</div>
                        <div class="stat-footer">Tracked releases</div>
                    </div>
                </div>

                <div class="section-heading">
                    <div>
                        <h2>Recent vulnerabilities</h2>
                        <p>Latest entries stored by the collectors</p>
                    </div>

                    <button
                        class="text-button"
                        onclick={() => page = 'vulnerabilities'}
                    >
                        View all →
                    </button>
                </div>

                <div class="search-container">
                    <input
                        type="search"
                        bind:value={search}
                        oninput={handleSearch}
                        placeholder="Search CVE, vendor or product..."
                        class="search-input"
                    />
                </div>

                <div class="table-container">
                    <table>
                        <thead>
                            <tr>
                                <th>CVE</th>
                                <th>VENDOR / PRODUCT</th>
                                <th>SEVERITY</th>
                                <th>EXPLOITED</th>
                                <th>DATE</th>
                            </tr>
                        </thead>

                        <tbody>
                            {#each vulnerabilities.slice(0, 10) as vuln}
                                <tr>
                                    <td class="cve-id">
                                        {vuln.cveId}
                                    </td>
                                    <td>
                                        <strong>{vuln.vendor || '—'}</strong>
                                        <small>{vuln.product || vuln.description}</small>
                                    </td>
                                    <td>
                                        <span class="severity {severityClass(vuln.severity)}">
                                            {vuln.severity}
                                        </span>
                                    </td>
                                    <td>
                                        {#if vuln.exploited}
                                            <span class="exploited">YES</span>
                                        {:else}
                                            <span class="muted">NO</span>
                                        {/if}
                                    </td>
                                    <td>{formatDate(vuln.publishedAt)}</td>
                                </tr>
                            {:else}
                                <tr>
                                    <td colspan="5" class="empty">
                                        {loading
                                            ? 'Loading vulnerabilities...'
                                            : 'No vulnerabilities collected yet.'}
                                    </td>
                                </tr>
                            {/each}
                        </tbody>
                    </table>
                </div>

                <div class="section-heading">
                    <div>
                        <h2>Data sources</h2>
                        <p>Collector health and synchronization status</p>
                    </div>

                    <button
                        class="text-button"
                        onclick={() => page = 'sources'}
                    >
                        View sources →
                    </button>
                </div>

                <div class="source-grid">
                    {#each sources as source}
                        <div class="source-card">
                            <div>
                                <strong>{source.name}</strong>
                                <small>
                                    {source.lastSuccess
                                        ? `Last success: ${formatDate(source.lastSuccess)}`
                                        : 'No successful collection'}
                                </small>
                            </div>

                            <span class="source-status {source.status}">
                                {source.status}
                            </span>
                        </div>
                    {:else}
                        <div class="empty">
                            No sources registered yet.
                        </div>
                    {/each}
                </div>
            </section>

        {:else if page === 'vulnerabilities'}
            <section class="content">
                <div class="welcome">
                    <div>
                        <h2>Vulnerability database</h2>
                        <p>
                            Browse and search collected CVEs.
                        </p>
                    </div>
                </div>

                <div class="filters">
                    <input
                        type="search"
                        placeholder="Search CVE, vendor or product..."
                        bind:value={search}
                    />

                    <label class="filter-checkbox">
                        <input type="checkbox" bind:checked={exploitedOnly} />
                        Exploited only
                    </label>

                    <span class="result-count">
                        {filteredVulnerabilities.length} results
                    </span>
                </div>

                <div class="table-container">
                    <table>
                        <thead>
                            <tr>
                                <th>CVE</th>
                                <th>VENDOR / PRODUCT</th>
                                <th>SEVERITY</th>
                                <th>CVSS</th>
                                <th>EXPLOITED</th>
                                <th>DATE</th>
                            </tr>
                        </thead>

                        <tbody>
                            {#each filteredVulnerabilities as vuln}
                                <tr>
                                    <td class="cve-id">
                                        <a
                                            href={vuln.reference}
                                            target="_blank"
                                            rel="noopener noreferrer"
                                        >
                                            {vuln.cveId}
                                        </a>
                                    </td>
                                    <td>
                                        <strong>{vuln.vendor || '—'}</strong>
                                        <small>
                                            {vuln.product || vuln.description}
                                        </small>
                                    </td>
                                    <td>
                                        <span class="severity {severityClass(vuln.severity)}">
                                            {vuln.severity}
                                        </span>
                                    </td>
                                    <td>{vuln.cvss ?? '—'}</td>
                                    <td>
                                        {#if vuln.exploited}
                                            <span class="exploited">YES</span>
                                        {:else}
                                            <span class="muted">NO</span>
                                        {/if}
                                    </td>
                                    <td>{formatDate(vuln.publishedAt)}</td>
                                </tr>
                            {:else}
                                <tr>
                                    <td colspan="6" class="empty">
                                        No matching vulnerabilities.
                                    </td>
                                </tr>
                            {/each}
                        </tbody>
                    </table>
                </div>
            </section>

            {:else if page === 'releases'}
                <Releases />

            {:else if page === 'sources'}
                <section class="content">
                    <div class="welcome">
                        <div>
                            <h2>Data source monitoring</h2>
                            <p>
                                Monitor the health of external intelligence collectors.
                            </p>
                        </div>
                    </div>

                    <div class="source-grid expanded">
                        {#each sources as source}
                            <div class="source-card">
                                <div>
                                    <strong>{source.name}</strong>

                                    <small>
                                        Last checked: {formatDate(source.lastChecked)}
                                    </small>

                                    <small>
                                        Last successful run: {formatDate(source.lastSuccess)}
                                    </small>

                                    <small>
                                        Items collected: {source.itemsCollected}
                                    </small>

                                    {#if source.lastError}
                                        <small class="error-text">
                                            {source.lastError}
                                        </small>
                                    {/if}
                                </div>

                                <span class="source-status {source.status}">
                                    {source.status}
                                </span>
                            </div>
                        {:else}
                            <div class="empty">
                                No data sources registered.
                            </div>
                        {/each}
                    </div>
                </section>
            {/if}

        <footer>
            PULSE THREAT INTELLIGENCE
            <span>
                {lastUpdated
                    ? `Last synchronization: ${lastUpdated.toLocaleTimeString('pt-PT')}`
                    : 'Waiting for synchronization'}
            </span>
        </footer>
    </main>
</div>
