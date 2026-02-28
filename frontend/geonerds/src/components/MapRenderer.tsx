"use client";

import { useMemo } from "react";

interface MapRendererProps {
  geojson: string;
  width?: number;
  height?: number;
}

interface GeoJSONPolygon {
  type: string;
  coordinates: number[][][];
}

/**
 * Renders a GeoJSON Polygon/MultiPolygon as an SVG with a world outline backdrop.
 * Projects lon/lat using equirectangular projection.
 */
export default function MapRenderer({ geojson, width = 400, height = 250 }: MapRendererProps) {
  const parsed: GeoJSONPolygon | null = useMemo(() => {
    try {
      return typeof geojson === "string" ? JSON.parse(geojson) : geojson;
    } catch {
      return null;
    }
  }, [geojson]);

  const svgContent = useMemo(() => {
    if (!parsed) return null;

    // Collect all rings (support Polygon and MultiPolygon)
    let rings: number[][][] = [];
    if (parsed.type === "Polygon") {
      rings = parsed.coordinates;
    } else if (parsed.type === "MultiPolygon") {
      for (const poly of (parsed as any).coordinates) {
        rings = rings.concat(poly);
      }
    }

    if (rings.length === 0) return null;

    // Flatten all points to compute bounding box
    const allPts = rings.flat();
    let minLon = Infinity, maxLon = -Infinity, minLat = Infinity, maxLat = -Infinity;
    for (const [lon, lat] of allPts) {
      if (lon < minLon) minLon = lon;
      if (lon > maxLon) maxLon = lon;
      if (lat < minLat) minLat = lat;
      if (lat > maxLat) maxLat = lat;
    }

    // Add 15% padding
    const lonSpan = maxLon - minLon || 10;
    const latSpan = maxLat - minLat || 10;
    const padLon = lonSpan * 0.15;
    const padLat = latSpan * 0.15;
    minLon -= padLon;
    maxLon += padLon;
    minLat -= padLat;
    maxLat += padLat;

    const adjustedLonSpan = maxLon - minLon;
    const adjustedLatSpan = maxLat - minLat;

    // Project: equirectangular (lon → x, lat → y inverted)
    const project = (lon: number, lat: number): [number, number] => {
      const x = ((lon - minLon) / adjustedLonSpan) * width;
      const y = ((maxLat - lat) / adjustedLatSpan) * height; // flip y
      return [x, y];
    };

    // Build SVG path strings for each ring
    const paths = rings.map((ring) => {
      const points = ring.map(([lon, lat]) => project(lon, lat));
      return points.map(([x, y], i) => (i === 0 ? `M${x},${y}` : `L${x},${y}`)).join(" ") + " Z";
    });

    // Draw grid lines
    const gridLines: string[] = [];
    const lonStep = Math.max(1, Math.round(adjustedLonSpan / 8));
    const latStep = Math.max(1, Math.round(adjustedLatSpan / 6));

    for (let lon = Math.ceil(minLon); lon <= Math.floor(maxLon); lon += lonStep) {
      const [x1, y1] = project(lon, minLat);
      const [x2, y2] = project(lon, maxLat);
      gridLines.push(`M${x1},${y1} L${x2},${y2}`);
    }
    for (let lat = Math.ceil(minLat); lat <= Math.floor(maxLat); lat += latStep) {
      const [x1, y1] = project(minLon, lat);
      const [x2, y2] = project(maxLon, lat);
      gridLines.push(`M${x1},${y1} L${x2},${y2}`);
    }

    return { paths, gridLines };
  }, [parsed, width, height]);

  if (!svgContent) {
    return (
      <div
        className="flex items-center justify-center rounded-lg border"
        style={{ width, height, backgroundColor: "var(--bg-card)", borderColor: "var(--border)" }}
      >
        <span style={{ color: "var(--text-muted)" }}>🗺️ Map unavailable</span>
      </div>
    );
  }

  return (
    <svg
      width={width}
      height={height}
      viewBox={`0 0 ${width} ${height}`}
      className="mx-auto rounded-lg border"
      style={{ backgroundColor: "#1e293b", borderColor: "var(--border)" }}
    >
      {/* Grid */}
      {svgContent.gridLines.map((d, i) => (
        <path key={`g${i}`} d={d} stroke="#334155" strokeWidth="0.5" fill="none" opacity="0.4" />
      ))}

      {/* Country highlight */}
      {svgContent.paths.map((d, i) => (
        <path
          key={i}
          d={d}
          fill="rgba(74, 222, 128, 0.35)"
          stroke="#4ade80"
          strokeWidth="2"
          strokeLinejoin="round"
        />
      ))}

      {/* Subtle glow effect */}
      <defs>
        <filter id="glow">
          <feGaussianBlur stdDeviation="3" result="blur" />
          <feMerge>
            <feMergeNode in="blur" />
            <feMergeNode in="SourceGraphic" />
          </feMerge>
        </filter>
      </defs>
      {svgContent.paths.map((d, i) => (
        <path
          key={`glow-${i}`}
          d={d}
          fill="none"
          stroke="#4ade80"
          strokeWidth="1"
          opacity="0.5"
          filter="url(#glow)"
        />
      ))}
    </svg>
  );
}
