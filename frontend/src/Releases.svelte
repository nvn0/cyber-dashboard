
<script>
    let releases = $state([]);
    let loading = $state(false);
    let error = $state('');

    let releaseSearch = $state('');
    let selectedProject = $state('');
    let showPrereleases = $state(true);

    let lastUpdated = $state(null);

    let projects = $derived(
        [...new Set(releases.map(r => r.project))].sort()
    );

    let filteredReleases = $derived(
        releases.filter(release => {
            const search = releaseSearch.trim().toLowerCase();

            const matchesSearch =
                !search ||
                release.project.toLowerCase().includes(search) ||
                release.version.toLowerCase().includes(search) ||
                release.title.toLowerCase().includes(search) ||
                release.description.toLowerCase().includes(search);

            const matchesProject =
                !selectedProject ||
                release.project === selectedProject;

            const matchesPrerelease =
                showPrereleases || !release.isPrerelease;

            return matchesSearch &&
                   matchesProject &&
                   matchesPrerelease;
        })
    );

    async function loadReleases() {
        loading = true;
        error = '';

        try {
            const response = await fetch('/api/releases?limit=100');

            if (!response.ok) {
                throw new Error(`HTTP ${response.status}`);
            }

            const data = await response.json();

            if (!Array.isArray(data)) {
                throw new Error('Invalid API response');
            }

            releases = data;
            lastUpdated = new Date();

        } catch (err) {
            error = `Failed to load releases: ${err.message}`;
        } finally {
            loading = false;
        }
    }

    function formatDate(value) {
        if (!value) return 'Unknown date';

        const date = new Date(value);

        if (Number.isNaN(date.getTime())) {
            return 'Unknown date';
        }

        return date.toLocaleString('en-GB', {
            year: 'numeric',
            month: 'short',
            day: '2-digit',
            hour: '2-digit',
            minute: '2-digit'
        });
    }

    function truncateDescription(value, maxLength = 220) {
        if (!value) return 'No description available.';

        const clean = value.trim();

        if (clean.length <= maxLength) return clean;

        return clean.slice(0, maxLength).trimEnd() + '...';
    }

    // Initial load only.
    loadReleases();
</script>

<section class="releases-page">

    <header class="releases-header">
        <div>
            <h1> Software Releases</h1>
            <p> Latest releases from monitored software projects.</p>
        </div>

        <button
            class="refresh-button"
            onclick={loadReleases}
            disabled={loading}
        >
            {loading ? 'Loading...' : '↻ Refresh'}
        </button>
    </header>

    <div class="release-stats">
        <div class="stat-card">
            <span class="stat-label">Total releases</span>
            <strong>{releases.length}</strong>
        </div>

        <div class="stat-card">
            <span class="stat-label">Projects monitored</span>
            <strong>{projects.length}</strong>
        </div>

        <div class="stat-card">
            <span class="stat-label">Filtered results</span>
            <strong>{filteredReleases.length}</strong>
        </div>
    </div>

    <div class="release-filters">

        <input
            type="search"
            placeholder="Search project, version..."
            bind:value={releaseSearch}
            class="search-input"
        />

        <select
            bind:value={selectedProject}
            class="project-select"
        >
            <option value="">All projects</option>

            {#each projects as project}
                <option value={project}>{project}</option>
            {/each}
        </select>

        <label class="prerelease-filter">
            <input
                type="checkbox"
                bind:checked={showPrereleases}
            />
            Include prereleases
        </label>

    </div>

    {#if lastUpdated}
        <p class="last-updated">
            Last updated: {lastUpdated.toLocaleTimeString('en-GB')}
        </p>
    {/if}

    {#if error}
        <div class="error-message">
            {error}
            <button onclick={loadReleases}>Retry</button>
        </div>
    {/if}

    {#if loading && releases.length === 0}
        <div class="empty-state">
            Loading releases...
        </div>

    {:else if filteredReleases.length === 0}
        <div class="empty-state">
            No releases found.
        </div>

    {:else}
        <div class="releases-list">

            {#each filteredReleases as release}
                <article class="release-card">

                    <div class="release-top">

                        <div class="release-project">
                            {release.project}
                        </div>

                        <div class="release-badges">
                            {#if release.isPrerelease}
                                <span class="badge prerelease">
                                    Prerelease
                                </span>
                            {:else}
                                <span class="badge stable">
                                    Stable
                                </span>
                            {/if}
                        </div>

                    </div>

                    <div class="release-title">
                        <h2>{release.title || release.version}</h2>
                        <span class="release-version">
                            {release.version}
                        </span>
                    </div>

                    <p class="release-description">
                        {truncateDescription(release.description)}
                    </p>

                    <footer class="release-footer">

                        <span class="release-date">
                            {formatDate(release.publishedAt)}
                        </span>

                        <a
                            href={release.url}
                            target="_blank"
                            rel="noopener noreferrer"
                            class="release-link"
                        >
                            View release ↗
                        </a>

                    </footer>

                </article>
            {/each}

        </div>
    {/if}

</section>

<style>
    .releases-page {
        width: 100%;
        color: var(--text-color, #e5e7eb);
    }

    .releases-header {
        display: flex;
        justify-content: space-between;
        align-items: center;
        gap: 16px;
        margin-bottom: 24px;
    }

    .releases-header h1 {
        margin: 0 0 6px;
        font-size: 1.6rem;
    }

    .releases-header p {
        margin: 0;
        color: var(--muted-color, #9ca3af);
    }

    .refresh-button {
        padding: 9px 16px;
        border: 1px solid var(--border-color, #374151);
        border-radius: 7px;
        background: var(--card-background, #1f2937);
        color: inherit;
        cursor: pointer;
    }

    .refresh-button:disabled {
        opacity: 0.5;
        cursor: wait;
    }

    .release-stats {
        display: grid;
        grid-template-columns: repeat(3, 1fr);
        gap: 14px;
        margin-bottom: 22px;
    }

    .stat-card {
        padding: 17px;
        border: 1px solid var(--border-color, #374151);
        border-radius: 9px;
        background: var(--card-background, #1f2937);
        display: flex;
        flex-direction: column;
        gap: 8px;
    }

    .stat-label {
        font-size: 0.85rem;
        color: var(--muted-color, #9ca3af);
    }

    .stat-card strong {
        font-size: 1.5rem;
    }

    .release-filters {
        display: flex;
        align-items: center;
        gap: 12px;
        flex-wrap: wrap;
        margin-bottom: 12px;
    }

    .search-input,
    .project-select {
        padding: 10px 12px;
        border: 1px solid var(--border-color, #374151);
        border-radius: 7px;
        background: var(--card-background, #1f2937);
        color: inherit;
        font-size: 0.9rem;
    }

    .search-input {
        flex: 1;
        min-width: 180px;
    }

    .project-select {
        min-width: 170px;
    }

    .prerelease-filter {
        display: flex;
        align-items: center;
        gap: 7px;
        font-size: 0.85rem;
        color: var(--muted-color, #9ca3af);
        cursor: pointer;
    }

    .last-updated {
        color: var(--muted-color, #9ca3af);
        font-size: 0.78rem;
        margin: 0 0 14px;
    }

    .releases-list {
        display: flex;
        flex-direction: column;
        gap: 12px;
    }

    .release-card {
        padding: 17px;
        border: 1px solid var(--border-color, #374151);
        border-radius: 9px;
        background: var(--card-background, #1f2937);
    }

    .release-top,
    .release-title,
    .release-footer {
        display: flex;
        justify-content: space-between;
        align-items: center;
        gap: 12px;
    }

    .release-project {
        font-size: 0.82rem;
        font-weight: 600;
        color: var(--muted-color, #9ca3af);
    }

    .release-badges {
        display: flex;
        gap: 6px;
    }

    .badge {
        font-size: 0.7rem;
        padding: 4px 8px;
        border-radius: 5px;
        font-weight: 600;
    }

    .stable {
        color: #86efac;
        background: #14532d;
    }

    .prerelease {
        color: #fcd34d;
        background: #713f12;
    }

    .release-title {
        justify-content: flex-start;
        flex-wrap: wrap;
        margin-top: 12px;
    }

    .release-title h2 {
        font-size: 1.05rem;
        margin: 0;
    }

    .release-version {
        font-family: monospace;
        font-size: 0.85rem;
        color: #93c5fd;
    }

    .release-description {
        color: var(--muted-color, #9ca3af);
        font-size: 0.88rem;
        line-height: 1.6;
        white-space: pre-line;
        overflow-wrap: anywhere;
        margin: 13px 0;
    }

    .release-footer {
        padding-top: 12px;
        border-top: 1px solid var(--border-color, #374151);
    }

    .release-date {
        font-size: 0.78rem;
        color: var(--muted-color, #9ca3af);
    }

    .release-link {
        color: #60a5fa;
        text-decoration: none;
        font-size: 0.85rem;
        font-weight: 600;
    }

    .release-link:hover {
        text-decoration: underline;
    }

    .empty-state {
        padding: 40px 20px;
        text-align: center;
        color: var(--muted-color, #9ca3af);
        border: 1px dashed var(--border-color, #374151);
        border-radius: 9px;
    }

    .error-message {
        padding: 14px;
        margin-bottom: 16px;
        border: 1px solid #991b1b;
        border-radius: 7px;
        color: #fca5a5;
    }

    .error-message button {
        margin-left: 12px;
        cursor: pointer;
    }

    @media (max-width: 650px) {
        .release-stats {
            grid-template-columns: 1fr;
        }

        .releases-header {
            align-items: flex-start;
            flex-direction: column;
        }

        .release-filters {
            align-items: stretch;
            flex-direction: column;
        }

        .search-input,
        .project-select {
            width: 100%;
            box-sizing: border-box;
        }
    }
</style>
