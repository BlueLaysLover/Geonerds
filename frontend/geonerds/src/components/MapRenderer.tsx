"use client";

import { useMemo, useEffect, useState } from "react";

interface MapRendererProps {
  /** ISO Alpha-2 country code to highlight (e.g. "FR", "US") */
  highlightCode: string;
}

// Natural Earth 110m world TopoJSON — small file, fast load
const WORLD_GEOJSON_URL =
  "https://cdn.jsdelivr.net/npm/world-atlas@2/countries-110m.json";

interface TopoGeometry {
  type: string;
  arcs: any[];
  properties: { name: string };
  id: string; // ISO 3166-1 numeric code
}

// ISO numeric → ISO alpha-2 mapping
const numericToAlpha2: Record<string, string> = {
  "004":"AF","008":"AL","012":"DZ","020":"AD","024":"AO","028":"AG","031":"AZ","032":"AR","036":"AU",
  "040":"AT","044":"BS","048":"BH","050":"BD","051":"AM","052":"BB","056":"BE","060":"BM",
  "064":"BT","068":"BO","070":"BA","072":"BW","076":"BR","084":"BZ","090":"SB","092":"VG",
  "096":"BN","100":"BG","104":"MM","108":"BI","112":"BY","116":"KH","120":"CM","124":"CA",
  "132":"CV","140":"CF","144":"LK","148":"TD","152":"CL","156":"CN","158":"TW","170":"CO",
  "174":"KM","178":"CG","180":"CD","184":"CK","188":"CR","191":"HR","192":"CU","196":"CY",
  "203":"CZ","204":"BJ","208":"DK","212":"DM","214":"DO","218":"EC","222":"SV","226":"GQ",
  "231":"ET","232":"ER","233":"EE","234":"FO","238":"FK","242":"FJ","246":"FI","250":"FR",
  "254":"GF","258":"PF","262":"DJ","266":"GA","268":"GE","270":"GM","275":"PS","276":"DE",
  "288":"GH","296":"KI","300":"GR","304":"GL","308":"GD","312":"GP","316":"GU","320":"GT",
  "324":"GN","328":"GY","332":"HT","336":"VA","340":"HN","344":"HK","348":"HU","352":"IS",
  "356":"IN","360":"ID","364":"IR","368":"IQ","372":"IE","376":"IL","380":"IT","384":"CI",
  "388":"JM","392":"JP","398":"KZ","400":"JO","404":"KE","408":"KP","410":"KR","414":"KW",
  "417":"KG","418":"LA","422":"LB","426":"LS","428":"LV","430":"LR","434":"LY","438":"LI",
  "440":"LT","442":"LU","450":"MG","454":"MW","458":"MY","462":"MV","466":"ML","470":"MT",
  "474":"MQ","478":"MR","480":"MU","484":"MX","492":"MC","496":"MN","498":"MD","499":"ME",
  "504":"MA","508":"MZ","512":"OM","516":"NA","520":"NR","524":"NP","528":"NL","540":"NC",
  "548":"VU","554":"NZ","558":"NI","562":"NE","566":"NG","570":"NU","578":"NO","586":"PK",
  "591":"PA","598":"PG","600":"PY","604":"PE","608":"PH","616":"PL","620":"PT","624":"GW",
  "626":"TL","630":"PR","634":"QA","642":"RO","643":"RU","646":"RW","659":"KN","662":"LC",
  "670":"VC","674":"SM","678":"ST","682":"SA","686":"SN","688":"RS","694":"SL","702":"SG",
  "703":"SK","704":"VN","705":"SI","706":"SO","710":"ZA","716":"ZW","720":"YE","724":"ES",
  "728":"SS","729":"SD","740":"SR","748":"SZ","752":"SE","756":"CH","760":"SY","762":"TJ",
  "764":"TH","768":"TG","776":"TO","780":"TT","784":"AE","788":"TN","792":"TR","795":"TM",
  "800":"UG","804":"UA","807":"MK","818":"EG","826":"GB","834":"TZ","840":"US","854":"BF",
  "858":"UY","860":"UZ","862":"VE","887":"YE","894":"ZM",
  "-99":"XK","900":"XK",
};

let worldDataCache: any = null;
let worldDataPromise: Promise<any> | null = null;

function loadWorldData(): Promise<any> {
  if (worldDataCache) return Promise.resolve(worldDataCache);
  if (worldDataPromise) return worldDataPromise;
  worldDataPromise = fetch(WORLD_GEOJSON_URL)
    .then((r) => r.json())
    .then((topo) => {
      worldDataCache = topo;
      return topo;
    });
  return worldDataPromise;
}

function decodeArcs(topo: any): number[][][] {
  const { arcs, transform } = topo;
  const decoded: number[][][] = [];
  const scale = transform?.scale || [1, 1];
  const translate = transform?.translate || [0, 0];

  for (const arc of arcs) {
    let x = 0, y = 0;
    const coords: number[][] = [];
    for (const [dx, dy] of arc) {
      x += dx;
      y += dy;
      coords.push([x * scale[0] + translate[0], y * scale[1] + translate[1]]);
    }
    decoded.push(coords);
  }
  return decoded;
}

function arcToCoords(arcIdx: number, decodedArcs: number[][][]): number[][] {
  if (arcIdx >= 0) {
    return decodedArcs[arcIdx];
  } else {
    return [...decodedArcs[~arcIdx]].reverse();
  }
}

function geometryToRings(geom: TopoGeometry, decodedArcs: number[][][]): number[][][] {
  const rings: number[][][] = [];
  if (geom.type === "Polygon") {
    for (const ring of geom.arcs) {
      let coords: number[][] = [];
      for (const arcIdx of ring) {
        coords = coords.concat(arcToCoords(arcIdx, decodedArcs));
      }
      rings.push(coords);
    }
  } else if (geom.type === "MultiPolygon") {
    for (const poly of geom.arcs) {
      for (const ring of poly) {
        let coords: number[][] = [];
        for (const arcIdx of ring) {
          coords = coords.concat(arcToCoords(arcIdx, decodedArcs));
        }
        rings.push(coords);
      }
    }
  }
  return rings;
}

// Full equirectangular world map constants
const W = 960;
const H = 500;

function project(lon: number, lat: number): [number, number] {
  const x = ((lon + 180) / 360) * W;
  const y = ((90 - lat) / 180) * H;
  return [x, y];
}

export default function MapRenderer({ highlightCode }: MapRendererProps) {
  const [worldData, setWorldData] = useState<any>(worldDataCache);

  useEffect(() => {
    if (!worldDataCache) {
      loadWorldData().then(setWorldData);
    }
  }, []);

  const svgContent = useMemo(() => {
    if (!worldData) return null;

    const objects = worldData.objects?.countries;
    if (!objects) return null;

    const decodedArcs = decodeArcs(worldData);
    const geometries: TopoGeometry[] = objects.geometries || [];

    const code = highlightCode.toUpperCase();

    // Build paths for all countries
    const countries: { alpha2: string; paths: string[] }[] = [];
    for (const g of geometries) {
      const alpha2 = numericToAlpha2[g.id] || "";
      const rings = geometryToRings(g, decodedArcs);
      const paths = rings.map((ring) => {
        const points = ring.map(([lon, lat]) => project(lon, lat));
        return points.map(([x, y], i) =>
          (i === 0 ? `M${x.toFixed(1)},${y.toFixed(1)}` : `L${x.toFixed(1)},${y.toFixed(1)}`)
        ).join(" ") + " Z";
      }).filter(p => p.length > 0);
      if (paths.length > 0) {
        countries.push({ alpha2, paths });
      }
    }

    return { countries, code };
  }, [worldData, highlightCode]);

  if (!worldData) {
    return (
      <div
        className="flex items-center justify-center rounded-xl border animate-pulse w-full"
        style={{ aspectRatio: `${W}/${H}`, backgroundColor: "#1e293b", borderColor: "var(--border)" }}
      >
        <span style={{ color: "var(--text-muted)" }}>🗺️ Loading map...</span>
      </div>
    );
  }

  if (!svgContent) {
    return (
      <div
        className="flex items-center justify-center rounded-xl border w-full"
        style={{ aspectRatio: `${W}/${H}`, backgroundColor: "#1e293b", borderColor: "var(--border)" }}
      >
        <span style={{ color: "var(--text-muted)" }}>🗺️ Map unavailable</span>
      </div>
    );
  }

  return (
    <svg
      width="100%"
      viewBox={`0 0 ${W} ${H}`}
      className="rounded-xl border w-full"
      style={{ backgroundColor: "#0f172a", borderColor: "var(--border)" }}
    >
      <rect x="0" y="0" width={W} height={H} fill="#0f172a" />

      {/* Background countries */}
      {svgContent.countries.map((c, ci) => {
        if (c.alpha2 === svgContent.code) return null;
        return c.paths.map((d, pi) => (
          <path
            key={`${ci}-${pi}`}
            d={d}
            fill="#1e293b"
            stroke="#334155"
            strokeWidth={0.5}
            opacity={0.7}
          />
        ));
      })}

      {/* Highlighted country — glow layer */}
      {svgContent.countries
        .filter((c) => c.alpha2 === svgContent.code)
        .flatMap((c, ci) =>
          c.paths.map((d, pi) => (
            <path
              key={`glow-${ci}-${pi}`}
              d={d}
              fill="none"
              stroke="#4ade80"
              strokeWidth={5}
              opacity={0.3}
            />
          ))
        )}

      {/* Highlighted country — solid fill */}
      {svgContent.countries
        .filter((c) => c.alpha2 === svgContent.code)
        .flatMap((c, ci) =>
          c.paths.map((d, pi) => (
            <path
              key={`hl-${ci}-${pi}`}
              d={d}
              fill="#4ade80"
              stroke="#22c55e"
              strokeWidth={1.5}
              opacity={1}
            />
          ))
        )}
    </svg>
  );
}
