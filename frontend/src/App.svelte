<script>
    import { onMount } from 'svelte';

    const API_INTERVAL = 2500;

    let metrics = $state(null);
    let traffic = $state(null);
    let apiOnline = $state(false);
    let lastUpdate = $state(null);
    let error = $state('');

    let selectedPeriod = $state('Live');

    async function fetchJSON(endpoint) {
        const response = await fetch(endpoint);

        if (!response.ok) {
            throw new Error(`HTTP ${response.status}`);
        }

        return response.json();
    }

    async function refresh() {
        try {
            const [newMetrics, newTraffic, health] = await Promise.all([
                fetchJSON('/api/metrics'),
                fetchJSON('/api/traffic'),
                fetchJSON('/api/health')
            ]);

            metrics = newMetrics;
            traffic = newTraffic;
            apiOnline = health.status === 'ok';
            lastUpdate = new Date();
            error = '';
        } catch (err) {
            apiOnline = false;
            error = err.message;
        }
    }

    onMount(() => {
        refresh();

        const interval = setInterval(refresh, API_INTERVAL);

        return () => clearInterval(interval);
    });

    function percentage(value, total) {
        if (!total) return 0;
        return Math.min(100, Math.max(0, (value / total) * 100));
    }

    function formatBytes(value) {
        return `${value.toFixed(1)} GB`;
    }

    function formatMbps(value) {
        return `${value.toFixed(1)} Mbps`;
    }

    function formatNumber(value) {
        return new Intl.NumberFormat('en-US').format(value ?? 0);
    }

    function formatUptime(seconds) {
        const days = Math.floor(seconds / 86400);
        const hours = Math.floor((seconds % 86400) / 3600);
        const minutes = Math.floor((seconds % 3600) / 60);
        const secs = seconds % 60;

        if (days > 0) return `${days}d ${hours}h ${minutes}m`;
        if (hours > 0) return `${hours}h ${minutes}m ${secs}s`;

        return `${minutes}m ${secs}s`;
    }

    function chartPoints(history, width = 600, height = 150) {
        if (!history?.length) return '';

        const values = history.map(point => point.value);
        const min = Math.min(...values, 0);
        const max = Math.max(...values, 1);
        const range = max - min || 1;

        return history.map((point, index) => {
            const x = (index / Math.max(1, history.length - 1)) * width;
            const y = height - ((point.value - min) / range) * height;

            return `${x},${y}`;
        }).join(' ');
    }

    function chartArea(history, width = 600, height = 150) {
        const points = chartPoints(history, width, height);

        if (!points) return '';

        return `0,${height} ${points} ${width},${height}`;
    }

    function currentTime() {
        return lastUpdate
            ? lastUpdate.toLocaleTimeString()
            : '--:--:--';
    }

    let cpuPercent = $derived(metrics?.cpu ?? 0);

    let memoryPercent = $derived(
        percentage(metrics?.memoryUsed ?? 0, metrics?.memoryTotal ?? 1)
    );

    let diskPercent = $derived(
        percentage(metrics?.diskUsed ?? 0, metrics?.diskTotal ?? 1)
    );
</script>

<svelte:head>
    <title>Pulse — Operations Dashboard</title>
</svelte:head>

<div class="app-shell">

    <!-- Sidebar -->

    <aside class="sidebar">
        <div class="brand">
            <div class="brand-icon">
                <span>✦</span>
            </div>

            <div>
                <h1>pulse<span>.</span></h1>
                <small>OPERATIONS</small>
            </div>
        </div>

        <div class="sidebar-section">
            <span class="section-label">MONITORING</span>

            <a class="nav-item active" href="#overview">
                <span>◫</span>
                Overview
            </a>

            <a class="nav-item" href="#resources">
                <span>▤</span>
                Resources
            </a>

            <a class="nav-item" href="#network">
                <span>⌁</span>
                Network
            </a>

            <a class="nav-item" href="#requests">
                <span>⌘</span>
                Requests
            </a>
        </div>

        <div class="sidebar-bottom">
            <div class="server-card">
                <div class="server-heading">
                    <span class:online={apiOnline} class="status-dot"></span>
                    <span>API SERVER</span>
                </div>

                <strong>{apiOnline ? 'Operational' : 'Unavailable'}</strong>
                <small>localhost:8080</small>
            </div>

            <div class="sidebar-footer">
                <span class="avatar">P</span>
                <div>
                    <strong>Pulse Monitor</strong>
                    <small>Dashboard v1.0</small>
                </div>
            </div>
        </div>
    </aside>

    <!-- Main content -->

    <main class="main-content" id="overview">

        <header class="topbar">
            <div>
                <div class="breadcrumb">Monitoring / <strong>Overview</strong></div>
                <h2>System overview</h2>
                <p class="subtitle">Real-time infrastructure monitoring</p>
            </div>

            <div class="topbar-right">
                <div class="live-indicator">
                    <span class:online={apiOnline} class="status-dot"></span>
                    {apiOnline ? 'LIVE' : 'OFFLINE'}
                </div>

                <div class="update-time">
                    <span>LAST UPDATE</span>
                    <strong>{currentTime()}</strong>
                </div>

                <button class="refresh-button" onclick={refresh} title="Refresh">
                    ↻
                </button>
            </div>
        </header>

        {#if error}
            <div class="error-banner">
                <span>⚠</span>
                API connection failed: {error}
            </div>
        {/if}

        {#if !metrics}
            <div class="loading">
                <div class="loader"></div>
                <p>Connecting to monitoring API...</p>
            </div>
        {:else}

            <!-- Resource cards -->

            <section class="section" id="resources">
                <div class="section-heading">
                    <div>
                        <h3>System resources</h3>
                        <p>Current resource utilization</p>
                    </div>

                    <span class="live-label">● LIVE DATA</span>
                </div>

                <div class="resource-grid">

                    <article class="card resource-card">
                        <div class="card-top">
                            <div class="metric-icon purple">◈</div>
                            <span class="metric-label">PROCESSOR</span>
                        </div>

                        <div class="resource-value">
                            <strong>{metrics.cpu.toFixed(1)}</strong>
                            <span>%</span>
                        </div>

                        <div class="progress-track">
                            <div class="progress-fill purple-fill"
                                style={`width:${cpuPercent}%`}></div>
                        </div>

                        <div class="card-footer">
                            <span>CPU utilization</span>
                            <strong>{cpuPercent.toFixed(1)}%</strong>
                        </div>
                    </article>

                    <article class="card resource-card">
                        <div class="card-top">
                            <div class="metric-icon blue">▥</div>
                            <span class="metric-label">MEMORY</span>
                        </div>

                        <div class="resource-value">
                            <strong>{metrics.memoryUsed.toFixed(1)}</strong>
                            <span>GB</span>
                        </div>

                        <div class="progress-track">
                            <div class="progress-fill blue-fill"
                                style={`width:${memoryPercent}%`}></div>
                        </div>

                        <div class="card-footer">
                            <span>Of {metrics.memoryTotal} GB</span>
                            <strong>{memoryPercent.toFixed(1)}%</strong>
                        </div>
                    </article>

                    <article class="card resource-card">
                        <div class="card-top">
                            <div class="metric-icon orange">▱</div>
                            <span class="metric-label">STORAGE</span>
                        </div>

                        <div class="resource-value">
                            <strong>{metrics.diskUsed.toFixed(1)}</strong>
                            <span>GB</span>
                        </div>

                        <div class="progress-track">
                            <div class="progress-fill orange-fill"
                                style={`width:${diskPercent}%`}></div>
                        </div>

                        <div class="card-footer">
                            <span>Of {metrics.diskTotal} GB</span>
                            <strong>{diskPercent.toFixed(1)}%</strong>
                        </div>
                    </article>

                    <article class="card resource-card uptime-card">
                        <div class="card-top">
                            <div class="metric-icon green">◷</div>
                            <span class="metric-label">UPTIME</span>
                        </div>

                        <div class="uptime-value">
                            {formatUptime(metrics.uptimeSeconds)}
                        </div>

                        <div class="uptime-decoration">
                            <span class="status-dot online"></span>
                            System running normally
                        </div>

                        <div class="card-footer">
                            <span>Since startup</span>
                            <strong>Active</strong>
                        </div>
                    </article>

                </div>
            </section>

            <!-- Charts -->

            <section class="chart-grid">

                <article class="card chart-card">
                    <div class="chart-header">
                        <div>
                            <h3>CPU utilization</h3>
                            <p>Processor usage over time</p>
                        </div>

                        <div class="chart-current purple-text">
                            {metrics.cpu.toFixed(1)}%
                        </div>
                    </div>

                    <div class="chart-legend">
                        <span class="legend-dot purple-dot"></span>
                        CPU Usage
                    </div>

                    <div class="chart-container">
                        <svg viewBox="0 0 600 150" preserveAspectRatio="none">
                            <defs>
                                <linearGradient id="cpuGradient" x1="0" y1="0" x2="0" y2="1">
                                    <stop offset="0%" stop-color="#9b87ff" stop-opacity=".28"/>
                                    <stop offset="100%" stop-color="#9b87ff" stop-opacity="0"/>
                                </linearGradient>
                            </defs>

                            {#each [0, 1, 2, 3] as line}
                                <line x1="0" x2="600"
                                    y1={line * 50} y2={line * 50}
                                    stroke="#292c3a" stroke-dasharray="4 5"/>
                            {/each}

                            <polygon
                                points={chartArea(metrics.cpuHistory)}
                                fill="url(#cpuGradient)"/>

                            <polyline
                                points={chartPoints(metrics.cpuHistory)}
                                fill="none"
                                stroke="#9b87ff"
                                stroke-width="3"
                                stroke-linecap="round"
                                stroke-linejoin="round"/>
                        </svg>
                    </div>

                    <div class="chart-axis">
                        <span>24 samples</span>
                        <span>Latest</span>
                    </div>
                </article>

                <article class="card chart-card">
                    <div class="chart-header">
                        <div>
                            <h3>Network throughput</h3>
                            <p>Incoming network traffic</p>
                        </div>

                        <div class="chart-current blue-text">
                            {formatMbps(metrics.networkInMbps)}
                        </div>
                    </div>

                    <div class="chart-legend">
                        <span class="legend-dot blue-dot"></span>
                        Download
                    </div>

                    <div class="chart-container">
                        <svg viewBox="0 0 600 150" preserveAspectRatio="none">
                            <defs>
                                <linearGradient id="networkGradient" x1="0" y1="0" x2="0" y2="1">
                                    <stop offset="0%" stop-color="#55aaff" stop-opacity=".25"/>
                                    <stop offset="100%" stop-color="#55aaff" stop-opacity="0"/>
                                </linearGradient>
                            </defs>

                            {#each [0, 1, 2, 3] as line}
                                <line x1="0" x2="600"
                                    y1={line * 50} y2={line * 50}
                                    stroke="#292c3a" stroke-dasharray="4 5"/>
                            {/each}

                            <polygon
                                points={chartArea(metrics.networkHistory)}
                                fill="url(#networkGradient)"/>

                            <polyline
                                points={chartPoints(metrics.networkHistory)}
                                fill="none"
                                stroke="#55aaff"
                                stroke-width="3"
                                stroke-linecap="round"
                                stroke-linejoin="round"/>
                        </svg>
                    </div>

                    <div class="chart-axis">
                        <span>24 samples</span>
                        <span>Latest</span>
                    </div>
                </article>

            </section>

            <!-- Network and requests -->

            <section class="bottom-grid">

                <article class="card detail-card" id="network">
                    <div class="section-heading compact">
                        <div>
                            <h3>Network activity</h3>
                            <p>Current traffic throughput</p>
                        </div>
                        <span class="metric-icon blue">⌁</span>
                    </div>

                    <div class="traffic-row">
                        <div class="traffic-icon download">↓</div>
                        <div class="traffic-info">
                            <span>Incoming</span>
                            <strong>{formatMbps(metrics.networkInMbps)}</strong>
                        </div>
                        <span class="traffic-direction">DOWNLOAD</span>
                    </div>

                    <div class="traffic-row">
                        <div class="traffic-icon upload">↑</div>
                        <div class="traffic-info">
                            <span>Outgoing</span>
                            <strong>{formatMbps(metrics.networkOutMbps)}</strong>
                        </div>
                        <span class="traffic-direction">UPLOAD</span>
                    </div>
                </article>

                <article class="card detail-card" id="requests">
                    <div class="section-heading compact">
                        <div>
                            <h3>HTTP requests</h3>
                            <p>API request statistics</p>
                        </div>
                        <span class="metric-icon purple">⌘</span>
                    </div>

                    <div class="request-total">
                        {formatNumber(traffic?.totalRequests)}
                        <span>Total requests</span>
                    </div>

                    <div class="request-stats">
                        <div>
                            <span class="stat-indicator green-dot"></span>
                            <span>In progress</span>
                            <strong>{formatNumber(traffic?.incomingNow)}</strong>
                        </div>

                        <div>
                            <span class="stat-indicator purple-dot"></span>
                            <span>Requests / sec</span>
                            <strong>{metrics.requestsPerSec.toFixed(1)}</strong>
                        </div>
                    </div>
                </article>

            </section>

            <footer class="dashboard-footer">
                <span>✦ PULSE MONITORING</span>
                <span>Auto-refresh: 2.5 seconds</span>
                <span>API: localhost:8080</span>
            </footer>

        {/if}
    </main>
</div>
