/*
  GeoNerd Competitive UI interactions.
  This file keeps the frontend light: no framework, just UI wiring.
*/

// --- WebSocket status (optional) ---
const wsDot = document.getElementById('wsDot');
const wsStatus = document.getElementById('wsStatus');
const wsLatency = document.getElementById('wsLatency');
const wsEnabled = document.body.dataset.ws === 'on';

function setWsStatus(online, latencyMs) {
  if (!wsDot || !wsStatus || !wsLatency) return;
  wsDot.style.background = online ? 'var(--accent)' : 'var(--danger)';
  wsDot.style.boxShadow = online
    ? '0 0 12px rgba(61, 240, 165, 0.7)'
    : '0 0 12px rgba(255, 93, 93, 0.7)';
  wsStatus.textContent = online ? 'Live' : 'Offline';
  wsLatency.textContent = online ? `${latencyMs} ms` : '-- ms';
}

function connectRealtime() {
  // This is a lightweight stub. Enable by setting <body data-ws="on">.
  // Update the URL when the backend exposes a gameplay websocket endpoint.
  const socket = new WebSocket('ws://localhost:8080/match');
  let lastPing = Date.now();

  socket.addEventListener('open', () => {
    setWsStatus(true, 18);
    socket.send(JSON.stringify({ type: 'ping' }));
    lastPing = Date.now();
  });

  socket.addEventListener('message', () => {
    const latency = Math.max(5, Date.now() - lastPing);
    setWsStatus(true, latency);
  });

  socket.addEventListener('close', () => {
    setWsStatus(false, 0);
  });

  socket.addEventListener('error', () => {
    setWsStatus(false, 0);
  });
}

setWsStatus(false, 0);
if (wsEnabled) {
  connectRealtime();
}

// --- Tabs (leaderboard) ---
document.querySelectorAll('[data-tabs] .tab').forEach((tab) => {
  tab.addEventListener('click', () => {
    const container = tab.closest('[data-tabs]');
    const panelRoot = container?.nextElementSibling;
    const target = tab.dataset.tab;
    if (!panelRoot || !target) return;

    container.querySelectorAll('.tab').forEach((btn) => btn.classList.remove('active'));
    tab.classList.add('active');

    panelRoot.querySelectorAll('.tab-panel').forEach((panel) => {
      panel.classList.toggle('active', panel.dataset.panel === target);
    });
  });
});

// --- Practice timer toggle ---
const timerToggle = document.getElementById('timerToggle');
if (timerToggle) {
  timerToggle.addEventListener('click', () => {
    const isOn = timerToggle.getAttribute('aria-pressed') === 'true';
    timerToggle.setAttribute('aria-pressed', String(!isOn));
    timerToggle.textContent = isOn ? 'Off' : 'On';
  });
}

// --- Map interactions ---
const mapBoard = document.getElementById('mapBoard');
const mapCoords = document.getElementById('mapCoords');

function updatePinFromEvent(event) {
  if (!mapBoard) return;
  const rect = mapBoard.getBoundingClientRect();
  const x = Math.min(Math.max(event.clientX - rect.left, 0), rect.width);
  const y = Math.min(Math.max(event.clientY - rect.top, 0), rect.height);
  const xPct = (x / rect.width) * 100;
  const yPct = (y / rect.height) * 100;

  mapBoard.style.setProperty('--pin-x', `${xPct}%`);
  mapBoard.style.setProperty('--pin-y', `${yPct}%`);

  if (mapCoords) {
    const lat = ((50 - yPct) * 1.8).toFixed(1);
    const lng = ((xPct - 50) * 3.6).toFixed(1);
    mapCoords.textContent = `Lat ${lat}, Lng ${lng}`;
  }
}

if (mapBoard) {
  mapBoard.addEventListener('click', updatePinFromEvent);

  // Keyboard nudges for precision play.
  document.addEventListener('keydown', (event) => {
    const step = event.shiftKey ? 2 : 0.6;
    const x = parseFloat(getComputedStyle(mapBoard).getPropertyValue('--pin-x')) || 50;
    const y = parseFloat(getComputedStyle(mapBoard).getPropertyValue('--pin-y')) || 50;

    let nextX = x;
    let nextY = y;

    if (event.key === 'ArrowUp') nextY -= step;
    if (event.key === 'ArrowDown') nextY += step;
    if (event.key === 'ArrowLeft') nextX -= step;
    if (event.key === 'ArrowRight') nextX += step;

    nextX = Math.min(Math.max(nextX, 0), 100);
    nextY = Math.min(Math.max(nextY, 0), 100);

    mapBoard.style.setProperty('--pin-x', `${nextX}%`);
    mapBoard.style.setProperty('--pin-y', `${nextY}%`);
  });
}

// --- Live score shimmer (mock real-time updates) ---
const scoreNodes = document.querySelectorAll('[data-score]');
setInterval(() => {
  scoreNodes.forEach((node) => {
    const current = Number(node.dataset.score || node.textContent || 0);
    const delta = Math.random() > 0.8 ? Math.floor(Math.random() * 6) : 0;
    const next = current + delta;
    node.dataset.score = String(next);
    node.textContent = String(next);
  });
}, 1400);
