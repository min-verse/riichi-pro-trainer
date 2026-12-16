// Offline city search for the Yaku Zodiac birth form. The whole list
// (public/data/cities.json, built by scripts/build-cities.mjs) is downloaded
// once and searched in the browser, so what someone types is never sent anywhere.
// City data: GeoNames (https://www.geonames.org), CC BY 4.0.

export interface City {
  name: string;
  region: string; // state or province; may be ""
  country: string; // English name
  lat: number; // degrees north
  lon: number; // degrees east
  zone: string; // IANA time zone
}

/** The file's compact form. Rows are sorted by population, largest first. */
export interface CityFile {
  zones: string[];
  admins: string[];
  rows: [name: string, ascii: string, country: string, admin: number, lat: number, lon: number, zone: number][];
}

export interface CityIndex {
  search(query: string, limit?: number): City[];
}

/** Lower case, without accents or punctuation, so "sao paulo" finds "São Paulo". */
export function fold(s: string): string {
  return s.normalize("NFD").replace(/\p{M}/gu, "").toLowerCase().replace(/[’'.]/g, "").replace(/[-\s]+/g, " ").trim();
}

export function indexCities(file: CityFile): CityIndex {
  const regionNames = new Intl.DisplayNames(["en"], { type: "region" });
  const countries = new Map<string, string>();
  const countryName = (code: string) => {
    let n = countries.get(code);
    if (n === undefined) countries.set(code, (n = regionNames.of(code) ?? code));
    return n;
  };
  const keys = file.rows.map(([name, ascii]) => (ascii ? [fold(name), fold(ascii)] : [fold(name)]));

  return {
    search(query, limit = 10) {
      // "paris, texas" or "london, ca": the part before the comma is the city.
      const [wanted, ...rest] = query.split(",").map(fold);
      if (wanted.length < 2) return [];
      const filters = rest.filter(Boolean);
      // Exact names first, then names starting with the text, then a later word
      // starting with it. Within each group the file's population order stands.
      const groups: number[][] = [[], [], []];
      for (let i = 0; i < file.rows.length; i++) {
        let best = 3;
        for (const k of keys[i]) {
          if (k === wanted) best = 0;
          else if (k.startsWith(wanted)) best = Math.min(best, 1);
          else if (k.includes(" " + wanted)) best = Math.min(best, 2);
        }
        if (best === 3) continue;
        if (filters.length) {
          const [, , code, admin] = file.rows[i];
          const places = [fold(countryName(code)), code.toLowerCase(), fold(file.admins[admin])];
          if (!filters.every((f) => places.some((p) => p.startsWith(f)))) continue;
        }
        groups[best].push(i);
      }
      return groups.flat().slice(0, limit).map((i) => {
        const [name, , code, admin, lat, lon, zone] = file.rows[i];
        return { name, region: file.admins[admin], country: countryName(code), lat, lon, zone: file.zones[zone] };
      });
    },
  };
}

export function cityLabel(c: City): string {
  return [c.name, c.region === c.name ? "" : c.region, c.country].filter(Boolean).join(", ");
}

let loading: Promise<CityIndex> | undefined;

/** Downloads and indexes the list once; a failed download can be retried. */
export function loadCities(): Promise<CityIndex> {
  loading ??= fetch("/data/cities.json")
    .then((res) => {
      if (!res.ok) throw new Error(`cities: ${res.status}`);
      return res.json() as Promise<CityFile>;
    })
    .then(indexCities)
    .catch((err) => {
      loading = undefined;
      throw err;
    });
  return loading;
}
