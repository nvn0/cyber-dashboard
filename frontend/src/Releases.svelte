
<script>
    let releases = $state([]);
    let loading = $state(false);
    let error = $state('');
    let search = $state('');
    let selectedProject = $state('');
    let showPrereleases = $state(true);
    let expandedProject = $state(null);

    let projects = $derived.by(() => {
        const grouped = new Map();

        for (const release of releases) {
            if (!grouped.has(release.project)) {
                grouped.set(release.project, []);
            }

            grouped.get(release.project).push(release);
        }

        return [...grouped.entries()]
            .map(([name, items]) => ({
                name,
                releases: items.sort(
                    (a, b) =>
                        new Date(b.publishedAt) -
                        new Date(a.publishedAt)
                )
            }))
            .sort((a, b) => a.name.localeCompare(b.name));
    });

    let filteredProjects = $derived(
        projects.filter(project => {
            const query = search.trim().toLowerCase();

            const matchesSearch =
                !query ||
                project.name.toLowerCase().includes(query) ||
                project.releases.some(r =>
                    `${r.version} ${r.title} ${r.description}`
                        .toLowerCase()
                        .includes(query)
                );

            const matchesProject =
                !selectedProject ||
                project.name === selectedProject;

            const matchesPrerelease =
                showPrereleases ||
                project.releases.some(r => !r.isPrerelease);

            return matchesSearch &&
                   matchesProject &&
                   matchesPrerelease;
        }).map(project => ({
            ...project,
            releases: showPrereleases
                ? project.releases
                : project.releases.filter(r => !r.isPrerelease)
        }))
    );

    let totalReleases = $derived(
        releases.filter(r => showPrereleases || !r.isPrerelease).length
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
        } catch (err) {
            error = err.message;
        } finally {
            loading = false;
        }
    }

    function formatDate(value) {
        if (!value) return 'Unknown';

        const date = new Date(value);

        if (Number.isNaN(date.getTime())) return 'Unknown';

        return date.toLocaleDateString('en-GB', {
            year: 'numeric',
            month: 'short',
            day: 'numeric'
        });
    }

    function toggleProject(name) {
        expandedProject =
            expandedProject === name ? null : name;
    }

    loadReleases();
</script>

<section class="releases-page">

    <header class="releases-header">
        <div>
            <h1>Software Releases</h1>
            <p>Latest versions of monitored software.</p>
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
            <span>Total projects</span>
            <strong>{projects.length}</strong>
        </div>

        <div class="stat-card">
            <span>Total releases</span>
            <strong>{totalReleases}</strong>
        </div>

        <div class="stat-card">
            <span>Showing</span>
            <strong>{filteredProjects.length}</strong>
        </div>
    </div>

    <div class="release-filters">
        <input
            type="search"
            placeholder="Search project or version..."
            bind:value={search}
        />

        <select bind:value={selectedProject}>
            <option value="">All projects</option>

            {#each projects as project (project.name)}
                <option value={project.name}>
                    {project.name}
                </option>
            {/each}
        </select>

        <label>
            <input
                type="checkbox"
                bind:checked={showPrereleases}
            />
            Include prereleases
        </label>
    </div>

    {#if error}
        <div class="error-message">
            {error}
            <button onclick={loadReleases}>Retry</button>
        </div>
    {/if}

    <div class="projects-panel">

        <div class="panel-header">
            <span>PROJECT</span>
            <span>LATEST VERSION</span>
        </div>

        {#if loading && releases.length === 0}
            <div class="empty-state">Loading releases...</div>

        {:else if filteredProjects.length === 0}
            <div class="empty-state">No projects found.</div>

        {:else}
            <div class="projects-scroll">

                {#each filteredProjects as project (project.name)}
                    {@const latest = project.releases[0]}

                    <div class="project-group">

                        <button
                            class="project-row"
                            class:expanded={expandedProject === project.name}
                            onclick={() => toggleProject(project.name)}
                        >
                            <div class="project-info">
                                <span class="chevron">
                                    {expandedProject === project.name ? '▾' : '›'}
                                </span>

                                <span class="project-name">
                                    {project.name}
                                </span>
                            </div>

                            <div class="version-info">
                                <span class="version">
                                    {latest?.version || 'Unknown'}
                                </span>

                                {#if latest?.isPrerelease}
                                    <span class="badge prerelease">
                                        Pre-release
                                    </span>
                                {:else}
                                    <span class="badge stable">
                                        Stable
                                    </span>
                                {/if}
                            </div>
                        </button>

                        {#if expandedProject === project.name}
                            <div class="release-details">

                                {#each project.releases as release (release.url)}
                                    <div class="release-entry">

                                        <div class="release-entry-main">
                                            <strong>{release.version}</strong>

                                            <span>
                                                {release.title}
                                            </span>

                                            <small>
                                                {formatDate(release.publishedAt)}
                                            </small>
                                        </div>

                                        <a
                                            href={release.url}
                                            target="_blank"
                                            rel="noopener noreferrer"
                                        >
                                            View ↗
                                        </a>

                                    </div>
                                {/each}

                            </div>
                        {/if}

                    </div>
                {/each}

            </div>
        {/if}

    </div>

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
        margin-bottom: 22px;
        gap: 15px;
    }

    .releases-header h1 {
        margin: 0 0 5px;
        font-size: 1.6rem;
    }

    .releases-header p {
        margin: 0;
        color: var(--muted-color, #9ca3af);
    }

    .refresh-button {
        padding: 9px 15px;
        border: 1px solid var(--border-color, #374151);
        border-radius: 7px;
        background: var(--card-background, #1f2937);
        color: inherit;
        cursor: pointer;
    }

    .release-stats {
        display: grid;
        grid-template-columns: repeat(3, 1fr);
        gap: 12px;
        margin-bottom: 20px;
    }

    .stat-card {
        display: flex;
        flex-direction: column;
        gap: 8px;
        padding: 15px;
        border: 1px solid var(--border-color, #374151);
        border-radius: 8px;
        background: var(--card-background, #1f2937);
    }

    .stat-card span {
        font-size: .82rem;
        color: var(--muted-color, #9ca3af);
    }

    .stat-card strong {
        font-size: 1.4rem;
    }

    .release-filters {
        display: flex;
        flex-wrap: wrap;
        gap: 12px;
        margin-bottom: 16px;
        align-items: center;
    }

    .release-filters input[type="search"],
    .release-filters select {
        padding: 10px 12px;
        border: 1px solid var(--border-color, #374151);
        border-radius: 7px;
        background: var(--card-background, #1f2937);
        color: inherit;
    }

    .release-filters input[type="search"] {
        flex: 1;
        min-width: 180px;
    }

    .release-filters label {
        display: flex;
        gap: 7px;
        align-items: center;
        font-size: .85rem;
        color: var(--muted-color, #9ca3af);
    }

    .projects-panel {
        border: 1px solid var(--border-color, #374151);
        border-radius: 9px;
        overflow: hidden;
        background: var(--card-background, #1f2937);
    }

    .panel-header {
        display: flex;
        justify-content: space-between;
        padding: 12px 17px;
        background: rgba(128, 128, 128, .06);
        border-bottom: 1px solid var(--border-color, #374151);
        color: var(--muted-color, #9ca3af);
        font-size: .72rem;
        font-weight: 700;
        letter-spacing: .06em;
    }

    .projects-scroll {
        max-height: 480px;
        overflow-y: auto;
        scrollbar-width: thin;
    }

    .project-group {
        border-bottom: 1px solid var(--border-color, #374151);
    }

    .project-group:last-child {
        border-bottom: none;
    }

    .project-row {
        display: flex;
        justify-content: space-between;
        align-items: center;
        width: 100%;
        min-height: 53px;
        padding: 10px 17px;
        border: none;
        background: transparent;
        color: inherit;
        cursor: pointer;
        text-align: left;
        gap: 12px;
    }

    .project-row:hover,
    .project-row.expanded {
        background: rgba(128, 128, 128, .08);
    }

    .project-info,
    .version-info {
        display: flex;
        align-items: center;
        gap: 11px;
        min-width: 0;
    }

    .project-name {
        font-size: .9rem;
        font-weight: 600;
    }

    .chevron {
        width: 12px;
        color: var(--muted-color, #9ca3af);
        font-size: 1.1rem;
    }

    .version-info {
        justify-content: flex-end;
        flex-shrink: 0;
    }

    .version {
        font-family: monospace;
        color: #93c5fd;
        font-size: .85rem;
    }

    .badge {
        font-size: .68rem;
        padding: 4px 7px;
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

    .release-details {
        padding: 4px 17px 12px 42px;
        background: rgba(128, 128, 128, .04);
    }

    .release-entry {
        display: flex;
        align-items: center;
        justify-content: space-between;
        gap: 12px;
        padding: 10px 0;
        border-bottom: 1px solid var(--border-color, #374151);
    }

    .release-entry:last-child {
        border-bottom: none;
    }

    .release-entry-main {
        display: flex;
        flex-direction: column;
        gap: 4px;
        min-width: 0;
    }

    .release-entry-main strong {
        font-family: monospace;
        font-size: .85rem;
    }

    .release-entry-main span,
    .release-entry-main small {
        color: var(--muted-color, #9ca3af);
        font-size: .78rem;
        overflow-wrap: anywhere;
    }

    .release-entry a {
        color: #60a5fa;
        text-decoration: none;
        font-size: .8rem;
        white-space: nowrap;
    }

    .empty-state {
        padding: 35px;
        text-align: center;
        color: var(--muted-color, #9ca3af);
    }

    .error-message {
        padding: 12px;
        margin-bottom: 14px;
        color: #fca5a5;
    }

    @media (max-width: 600px) {
        .release-stats {
            grid-template-columns: 1fr;
        }

        .releases-header {
            align-items: flex-start;
        }

        .release-filters {
            flex-direction: column;
            align-items: stretch;
        }

        .release-filters input[type="search"],
        .release-filters select {
            width: 100%;
            box-sizing: border-box;
        }

        .projects-scroll {
            max-height: 400px;
        }

        .badge {
            display: none;
        }
    }
</style>
