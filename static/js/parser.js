/**
 * Browser-safe parser: CSV -> employees -> locations with departments.
 * Exposes window.TalentMapParser.processCSV(csvText, companyFilter).
 */
(function (global) {
  /** Fallback for null/unknown location: show on Hawaii so we never have null lat/lng. */
  const UNKNOWN_LOCATION = { lat: 21.3069, lng: -157.8583, label: 'Unknown (Hawaii)' };

  const cityCoordinates = {
    'san francisco': [37.7749, -122.4194], 'san francisco bay area': [37.7749, -122.4194],
    'sf bay area': [37.7749, -122.4194], 'bay area': [37.7749, -122.4194],
    'menlo park': [37.4529, -122.1817], 'sunnyvale': [37.3688, -122.0363],
    'mountain view': [37.3861, -122.0839], 'palo alto': [37.4419, -122.1430],
    'cupertino': [37.3230, -122.0322], 'santa clara': [37.3541, -122.0488],
    'san jose': [37.3382, -122.8863], 'oakland': [37.8044, -122.2712],
    'fremont': [37.5485, -121.9886], 'berkeley': [37.8715, -122.2730], 'milpitas': [37.4323, -121.8996],
    'ann arbor': [42.2808, -83.7430], 'california': [36.7783, -119.4179],
    'new york': [40.7128, -74.0060], 'new york city': [40.7128, -74.0060], 'nyc': [40.7128, -74.0060],
    'brooklyn': [40.6782, -73.9442], 'seattle': [47.6062, -122.3321], 'bellevue': [47.6101, -122.2015],
    'redmond': [47.6740, -122.1215], 'los angeles': [34.0522, -118.2437], 'la': [34.0522, -118.2437],
    'san diego': [32.7157, -117.1611], 'austin': [30.2672, -97.7431], 'denver': [39.7392, -104.9903],
    'boston': [42.3601, -72.0589], 'cambridge': [42.3736, -71.1097], 'chicago': [41.8781, -87.6298],
    'washington': [38.9072, -77.0369], 'washington dc': [38.9072, -77.0369], 'dc': [38.9072, -77.0369],
    'atlanta': [33.7490, -84.3880], 'miami': [25.7617, -80.1918], 'dallas': [32.7767, -96.7970],
    'houston': [29.7604, -95.3698], 'phoenix': [33.4484, -112.0740], 'philadelphia': [39.9526, -75.1652],
    'portland': [45.5152, -122.6784], 'salt lake city': [40.7608, -111.8910],
    'london': [51.5074, -0.1278], 'greater london': [51.5074, -0.1278],
    'dublin': [53.3498, -6.2603], 'amsterdam': [52.3676, 4.9041], 'berlin': [52.5200, 13.4050],
    'munich': [48.1351, 11.5820], 'paris': [48.8566, 2.3522], 'zurich': [47.3769, 8.5417],
    'tel aviv': [32.0853, 34.7818], 'singapore': [1.3521, 103.8198], 'tokyo': [35.6762, 139.6503],
    'sydney': [-33.8688, 151.2093], 'toronto': [43.6532, -79.3832], 'vancouver': [49.2827, -123.1207],
    'montreal': [45.5017, -73.5673], 'bangalore': [12.9716, 77.5946], 'bengaluru': [12.9716, 77.5946],
    'hyderabad': [17.3850, 78.4867], 'mumbai': [19.0760, 72.8777], 'remote': [20, 0],
    'united states': [39.8283, -98.5795], 'usa': [39.8283, -98.5795], 'united kingdom': [55.3781, -3.4360],
    'uk': [55.3781, -3.4360], 'canada': [56.1304, -106.3468], 'germany': [51.1657, 10.4515],
    'india': [20.5937, 78.9629], 'china': [35.8617, 104.1954], 'shanghai': [31.2304, 121.4737],
    'beijing': [39.9042, 116.4074], 'hong kong': [22.3193, 114.1694], 'hong kong sar': [22.3193, 114.1694],
  };

  function resolveLocation(location) {
    if (!location || typeof location !== 'string') return null;
    const raw = location.trim();
    if (!raw) return null;
    const lower = raw.toLowerCase();
    const parts = lower.split(/[\s,;|]+/).map(function (p) { return p.trim(); }).filter(Boolean);
    for (let i = 0; i < parts.length; i++) {
      const key = parts.slice(0, i + 1).join(' ');
      if (cityCoordinates[key]) {
        const c = cityCoordinates[key];
        return { lat: c[0], lng: c[1], label: raw, cityKey: key };
      }
    }
    if (cityCoordinates[parts[0]]) {
      const c = cityCoordinates[parts[0]];
      return { lat: c[0], lng: c[1], label: raw, cityKey: parts[0] };
    }
    return null;
  }

  /** Geographic regions: cities in the same region become one pin (e.g. SF Bay Area). */
  const GEO_REGIONS = [
    { id: 'sf_bay_area', label: 'SF Bay Area', lat: 37.7749, lng: -122.4194, cityKeys: ['san francisco', 'san francisco bay area', 'sf bay area', 'bay area', 'oakland', 'san jose', 'berkeley', 'fremont', 'milpitas', 'palo alto', 'mountain view', 'sunnyvale', 'cupertino', 'santa clara', 'menlo park'] },
    { id: 'greater_nyc', label: 'New York Metro', lat: 40.7128, lng: -74.0060, cityKeys: ['new york', 'new york city', 'nyc', 'brooklyn'] },
    { id: 'greater_seattle', label: 'Seattle Metro', lat: 47.6062, lng: -122.3321, cityKeys: ['seattle', 'bellevue', 'redmond'] },
    { id: 'greater_la', label: 'Greater Los Angeles', lat: 34.0522, lng: -118.2437, cityKeys: ['los angeles', 'la'] },
    { id: 'greater_boston', label: 'Greater Boston', lat: 42.3601, lng: -71.0589, cityKeys: ['boston', 'cambridge'] },
    { id: 'greater_london', label: 'Greater London', lat: 51.5074, lng: -0.1278, cityKeys: ['london', 'greater london'] },
  ];
  function getRegionForCityKey(cityKey) {
    if (!cityKey) return null;
    const k = String(cityKey).toLowerCase();
    for (let i = 0; i < GEO_REGIONS.length; i++) {
      if (GEO_REGIONS[i].cityKeys.indexOf(k) !== -1) return GEO_REGIONS[i];
    }
    return null;
  }

  const TIER_PATTERNS = [
    { tier: 0, patterns: [/ceo\b/i, /chief executive/i, /\bpresident\b/i] },
    { tier: 1, patterns: [/cto\b/i, /cfo\b/i, /coo\b/i, /cmo\b/i, /chief\s+\w+\s+officer/i] },
    { tier: 2, patterns: [/senior\s+director/i, /sr\.?\s+director/i] },
    { tier: 3, patterns: [/\bdirector\b/i, /head\s+of\s+/i] },
    { tier: 4, patterns: [/senior\s+manager/i, /manager\s+ii/i, /engineering\s+leader/i] },
    { tier: 5, patterns: [/\bmanager\b/i, /tech\s+lead\s+manager/i, /\btlm\b/i, /team\s+lead/i] },
    { tier: 6, patterns: [/tech\s+lead/i, /principal\s+engineer/i, /principal\s+ic/i] },
    { tier: 7, patterns: [/staff\s+engineer/i, /staff\s+scientist/i, /senior\s+staff/i] },
    { tier: 8, patterns: [/senior\s+engineer/i, /senior\s+\w+/i, /sr\.?\s+engineer/i] },
    { tier: 9, patterns: [/engineer/i, /scientist/i, /designer/i, /analyst/i] },
  ];

  const tierLevelNames = {
    0: 'Top Executive', 1: 'C-Suite Leadership', 2: 'Senior Directors',
    3: 'Directors & Heads', 4: 'Senior Managers', 5: 'Managers & Team Leads',
    6: 'Tech Leads & Principal ICs', 7: 'Staff Engineers', 8: 'Senior Engineers', 9: 'Engineers',
  };

  function inferTier(title) {
    if (!title || typeof title !== 'string') return 9;
    const t = title.trim();
    for (let i = 0; i < TIER_PATTERNS.length; i++) {
      const tierPattern = TIER_PATTERNS[i];
      for (let j = 0; j < tierPattern.patterns.length; j++) {
        if (tierPattern.patterns[j].test(t)) return tierPattern.tier;
      }
    }
    return 9;
  }

  const DEPARTMENT_KEYWORDS = [
    { dept: 'AI & Machine Learning', keywords: ['machine learning', 'ml engineer', 'ml ', ' ml', 'applied scientist', 'ai engineer', 'deep learning', 'computer vision'] },
    { dept: 'Perception', keywords: ['perception', 'sensor fusion', 'lidar', 'camera'] },
    { dept: 'Motion Planning', keywords: ['planning', 'planner', 'prediction', 'motion planning', 'path planning'] },
    { dept: 'Simulation', keywords: ['simulation', ' sim ', 'simulation engineer'] },
    { dept: 'Controls Engineering', keywords: ['controls engineer', 'controls engineering', 'control systems', 'control system', 'vehicle dynamics'] },
    { dept: 'Thermal & HVAC', keywords: ['thermal', ' hvac', 'hvac', ' hv ', 'climate', 'heating', 'cooling', 'thermal management'] },
    { dept: 'Connectivity', keywords: ['connectivity', 'connected vehicle', 'telematics', 'v2x', 'vehicle connectivity'] },
    { dept: 'Embedded Engineering', keywords: ['embedded engineer', 'embedded software', 'embedded systems', 'firmware engineer', 'firmware', 'embedded security', 'embedded sw', 'bsp ', ' low-level'] },
    { dept: 'Software Engineering', keywords: ['software engineer', 'software development', 'software developer', 'sw engineer', 'application engineer', 'backend', 'frontend', 'full stack', 'fullstack'] },
    { dept: 'Systems Engineering', keywords: ['system engineer', 'systems engineer', 'systems integration', 'integration engineer', 'systems architect'] },
    { dept: 'Hardware Engineering', keywords: ['hardware engineer', 'hardware development', 'electrical engineer', 'electrical engineering', 'mechanical engineer', 'mechanical engineering', 'ee ', 'electromechanical'] },
    { dept: 'Infrastructure & Platform', keywords: ['infrastructure', 'platform engineer', 'cloud', 'devops', 'sre ', ' site reliability', 'platform'] },
    { dept: 'Data Engineering', keywords: ['data engineer', 'data platform', 'data science', 'analytics engineer', 'data analyst'] },
    { dept: 'R&D', keywords: [' r&d', 'r&d ', 'research and development', 'research engineer', 'research scientist'] },
    { dept: 'Powertrain', keywords: ['powertrain', 'power train', 'propulsion', 'battery', ' bms ', 'battery management', 'electrification', 'ev ', ' bev ', 'hev'] },
    { dept: 'ADAS & Autonomy', keywords: ['adas', 'advanced driver', 'autonomous', 'autonomy', 'driver assist', 'self-driving'] },
    { dept: 'Chassis & Body', keywords: ['chassis', 'body engineer', 'body-in-white', 'interior', 'exterior', 'trim', 'closures', 'stamping'] },
    { dept: 'Safety', keywords: ['safety', 'functional safety', 'safety engineer', 'homologation'] },
    { dept: 'Test & Validation', keywords: ['test engineer', 'validation', 'sdet', ' qa ', 'quality engineer', 'quality assurance', 'verification', 'dv ', 'pv ', 'vehicle test'] },
    { dept: 'Technical Program Management', keywords: ['program manager', ' tpm ', 'technical program', 'project manager', 'technical project'] },
    { dept: 'Product Management', keywords: ['product manager', 'product management', 'group product', 'product owner'] },
    { dept: 'Product Design', keywords: ['product design', ' ux ', ' ui ', 'user experience', 'designer', 'industrial design', 'hmi '] },
    { dept: 'Fleet Operations', keywords: ['fleet', 'fleet operations', 'fleet management'] },
    { dept: 'Manufacturing', keywords: ['manufacturing', ' mfg ', 'production', 'operations engineer', 'plant ', 'assembly'] },
    { dept: 'Supply Chain', keywords: ['supply chain', 'procurement', 'sourcing manager', 'purchasing', 'logistics'] },
    { dept: 'Talent Acquisition & Recruiting', keywords: ['talent acquisition', 'recruiting', 'recruiter', 'sourcer', 'sourcing', 'talent partner', 'staffing', ' ta ', 'technical recruiter', 'engineering recruiter'] },
    { dept: 'Legal & Compliance', keywords: ['legal', 'counsel', 'attorney', 'compliance', 'general counsel'] },
    { dept: 'Finance', keywords: ['finance', 'fp&a', 'accounting', 'controller', 'cfo'] },
    { dept: 'HR & People', keywords: ['people partner', 'hr business', 'human resources', ' hr ', 'people operations', 'talent development'] },
    { dept: 'Marketing', keywords: ['marketing', 'brand', 'growth', 'demand gen'] },
    { dept: 'Sales', keywords: ['sales', 'account executive', 'business development', ' bd '] },
    { dept: 'Autonomy & Robotics', keywords: ['robotics', 'robot', 'autonomous systems'] },
  ];

  var ENGINEERING_MANAGER_SUBTYPES = [
    { pattern: /software|application|web|full.?stack/i, dept: 'Software Engineering' },
    { pattern: /hardware|electrical|mechanical|physical/i, dept: 'Hardware Engineering' },
    { pattern: /systems|integration/i, dept: 'Systems Engineering' },
    { pattern: /embedded|firmware/i, dept: 'Embedded Engineering' },
    { pattern: /data|analytics/i, dept: 'Data Engineering' },
    { pattern: /infrastructure|platform|cloud|devops|sre/i, dept: 'Infrastructure & Platform' },
    { pattern: /test|qa|quality|validation|sdet/i, dept: 'Test & Validation' },
    { pattern: /machine learning|ml |perception|autonomy|robotics/i, dept: 'AI & Machine Learning' },
    { pattern: /controls|control system/i, dept: 'Controls Engineering' },
  ];

  const departmentColors = {
    'AI & Machine Learning': '#3498DB', 'Perception': '#3498DB', 'Motion Planning': '#3498DB',
    'Simulation': '#16A085', 'Software Engineering': '#27AE60', 'Systems Engineering': '#E67E22',
    'Hardware Engineering': '#9B59B6', 'Infrastructure & Platform': '#7F8C8D',
    'Data Engineering': '#27AE60', 'Product Management': '#E91E63', 'Product Design': '#E91E63',
    'Technical Program Management': '#E91E63', 'Safety': '#F39C12', 'Test & Validation': '#F39C12',
    'Fleet Operations': '#7F8C8D', 'Other': '#95A5A6',
    'Talent Acquisition & Recruiting': '#9B59B6', 'Controls Engineering': '#1ABC9C',
    'Embedded Engineering': '#27AE60', 'Manufacturing': '#7F8C8D', 'Supply Chain': '#95A5A6',
    'Legal & Compliance': '#34495E', 'Finance': '#2ECC71', 'HR & People': '#9B59B6',
    'Marketing': '#E74C3C', 'Sales': '#E67E22', 'Autonomy & Robotics': '#3498DB',
    'Engineering (general)': '#27AE60',
    'Thermal & HVAC': '#1ABC9C', 'Connectivity': '#3498DB', 'R&D': '#9B59B6', 'Powertrain': '#E67E22',
    'ADAS & Autonomy': '#3498DB', 'Chassis & Body': '#7F8C8D',
    Engineering: '#27AE60', Product: '#E91E63', Operations: '#7F8C8D', 'G&A': '#95A5A6',
  };

  function inferDepartment(title) {
    if (!title || typeof title !== 'string') return 'Other';
    const t = title.trim();
    const lower = t.toLowerCase();
    for (var i = 0; i < DEPARTMENT_KEYWORDS.length; i++) {
      var d = DEPARTMENT_KEYWORDS[i];
      for (var j = 0; j < d.keywords.length; j++) {
        if (lower.indexOf(d.keywords[j].toLowerCase()) !== -1) return d.dept;
      }
    }
    if (/\b(engineering\s+manager|manager\s+of\s+engineering|director\s+of\s+engineering|vp\s+of\s+engineering|head\s+of\s+engineering)/i.test(t)) {
      for (var k = 0; k < ENGINEERING_MANAGER_SUBTYPES.length; k++) {
        if (ENGINEERING_MANAGER_SUBTYPES[k].pattern.test(t)) return ENGINEERING_MANAGER_SUBTYPES[k].dept;
      }
      return 'Engineering (general)';
    }
    if (/\bengineer\b|\bengineering\b/.test(lower)) return 'Engineering (general)';
    if (/\brecruit|\bsourcer\b|talent\s+acquisition|staffing\b/.test(lower)) return 'Talent Acquisition & Recruiting';
    if (/\b(technical\s+)?specialist\b|\bmanager\b|\bdirector\b|\blead\b|\bprincipal\b|\barchitect\b|\banalyst\b|\bconsultant\b/i.test(lower)) return 'Engineering (general)';
    var extracted = extractFromTitle(title);
    if (extracted && extracted.length > 2) return extracted;
    return 'Other';
  }

  /** Extract team/org label from title text so values are generated from data, not a fixed list. */
  function extractFromTitle(title) {
    if (!title || typeof title !== 'string') return '';
    const t = title.trim();
    if (!t) return '';
    const ofMatch = t.match(/\b(?:director|head|vp|vice president|lead|manager)\s+of\s+([^,|\-]+)/i);
    if (ofMatch && ofMatch[1]) return ofMatch[1].trim();
    const afterComma = t.match(/,\s*([^,|\-]+?)(?:\s*[|\-]|$)/);
    if (afterComma && afterComma[1]) return afterComma[1].trim();
    const afterDash = t.match(/\s+[|\-]\s+([^,|\-]+)/);
    if (afterDash && afterDash[1]) return afterDash[1].trim();
    const firstPart = t.split(/[,|\-]/)[0];
    if (firstPart && firstPart.trim().length > 2) return firstPart.trim();
    return '';
  }

  /** Map team/department to broader Org (Engineering, Product, Operations, etc.). */
  const TEAM_TO_ORG = {
    'AI & Machine Learning': 'Engineering', 'Perception': 'Engineering', 'Motion Planning': 'Engineering',
    'Simulation': 'Engineering', 'Software Engineering': 'Engineering', 'Systems Engineering': 'Engineering',
    'Hardware Engineering': 'Engineering', 'Infrastructure & Platform': 'Engineering', 'Data Engineering': 'Engineering',
    'Technical Program Management': 'Engineering', 'Safety': 'Engineering', 'Test & Validation': 'Engineering',
    'Controls Engineering': 'Engineering', 'Embedded Engineering': 'Engineering', 'Engineering (general)': 'Engineering',
    'Autonomy & Robotics': 'Engineering', 'Thermal & HVAC': 'Engineering', 'Connectivity': 'Engineering',
    'R&D': 'Engineering', 'Powertrain': 'Engineering', 'ADAS & Autonomy': 'Engineering', 'Chassis & Body': 'Engineering',
    'Product Management': 'Product', 'Product Design': 'Product',
    'Fleet Operations': 'Operations', 'Manufacturing': 'Operations', 'Supply Chain': 'Operations',
    'Talent Acquisition & Recruiting': 'Operations',
    'Legal & Compliance': 'G&A', 'Finance': 'G&A', 'HR & People': 'G&A',
    'Marketing': 'G&A', 'Sales': 'G&A',
  };
  function inferOrgFromTeam(team) {
    if (!team || typeof team !== 'string') return 'Other';
    const t = team.trim();
    if (!t) return 'Other';
    if (TEAM_TO_ORG[t]) return TEAM_TO_ORG[t];
    const lower = t.toLowerCase();
    if (lower.indexOf('engineer') !== -1 || lower.indexOf('infrastructure') !== -1 || lower.indexOf('platform') !== -1 || lower.indexOf('software') !== -1 || lower.indexOf('controls') !== -1) return 'Engineering';
    if (lower.indexOf('product') !== -1 || lower.indexOf('pm') !== -1) return 'Product';
    if (lower.indexOf('design') !== -1 || lower.indexOf('ux') !== -1) return 'Product';
    if (lower.indexOf('recruit') !== -1 || lower.indexOf('sourcer') !== -1 || lower.indexOf('talent acquisition') !== -1) return 'Operations';
    return t;
  }

  function parseRow(line, sep) {
    const out = [];
    let cur = '';
    let inQuotes = false;
    for (let i = 0; i < line.length; i++) {
      const ch = line[i];
      if (ch === '"') {
        if (inQuotes && line[i + 1] === '"') {
          cur += '"';
          i++;
        } else {
          inQuotes = !inQuotes;
        }
      }
      else if (inQuotes) cur += ch;
      else if (ch === sep) { out.push(cur.trim()); cur = ''; }
      else cur += ch;
    }
    out.push(cur.trim());
    return out;
  }

  /** Split CSV text into logical rows. Newlines inside quoted fields do not start a new row. */
  function splitCSVRows(text) {
    var rows = [];
    var cur = '';
    var inQuotes = false;
    var i = 0;
    var s = text || '';
    while (i < s.length) {
      var ch = s[i];
      if (ch === '"') {
        if (inQuotes && s[i + 1] === '"') { cur += '"'; i += 2; continue; }
        inQuotes = !inQuotes;
        cur += ch;
        i++;
        continue;
      }
      if (inQuotes) {
        cur += ch;
        i++;
        continue;
      }
      if (ch === '\r' || ch === '\n') {
        if (ch === '\r' && s[i + 1] === '\n') i++;
        rows.push(cur);
        cur = '';
        i++;
        continue;
      }
      cur += ch;
      i++;
    }
    if (cur.length > 0) rows.push(cur);
    return rows;
  }

  function parseCSV(text) {
    var t = (text || '').replace(/\uFEFF/g, '');
    const lines = splitCSVRows(t).filter(function (l) { return l.trim(); });
    if (lines.length < 2) return [];
    const header = lines[0];
    const sep = header.indexOf('\t') !== -1 ? '\t' : ',';
    const rawCols = parseRow(header, sep);
    const cols = rawCols.map(function (c) { return (c || '').replace(/\uFEFF/g, '').trim() || 'Column'; });
    const rows = [];
    for (let i = 1; i < lines.length; i++) {
      const cells = parseRow(lines[i], sep);
      const row = {};
      for (let j = 0; j < cols.length; j++) row[cols[j]] = cells[j] != null ? String(cells[j]).trim() : '';
      rows.push(row);
    }
    return rows;
  }

  function normalizeColumnName(name) {
    return (name || '').replace(/\uFEFF/g, '').replace(/[\u200B-\u200D\uFEFF]/g, '').trim().toLowerCase().replace(/\s+/g, ' ');
  }

  /** Normalize any bucket/group key so capitalization and spacing don't create separate buckets. */
  function normalizeBucketKey(val) {
    if (val == null || typeof val !== 'string') return '';
    var s = val.trim().toLowerCase().replace(/\s+/g, ' ');
    return s;
  }

  /** Format a normalized bucket key for display (title-case, special cases for G&A, Other). */
  function formatBucketLabelForDisplay(val) {
    if (val == null || typeof val !== 'string') return '';
    var n = normalizeBucketKey(val);
    if (!n) return '';
    if (n === 'g&a') return 'G&A';
    if (n === 'other') return 'Other';
    return n.split(' ').map(function (w) { return w.charAt(0).toUpperCase() + w.slice(1); }).join(' ');
  }

  function findColumn(row, candidates) {
    const keys = Object.keys(row);
    const normalized = {};
    for (let i = 0; i < keys.length; i++) normalized[normalizeColumnName(keys[i])] = keys[i];
    for (let i = 0; i < candidates.length; i++) {
      const n = normalizeColumnName(candidates[i]);
      if (normalized[n]) return row[normalized[n]];
    }
    return '';
  }

  /** Normalize to canonical https://www.linkedin.com/in/{slug} to avoid 404s from non-www or malformed URLs */
  function normalizeLinkedInUrl(url) {
    if (!url || typeof url !== 'string') return '';
    var s = String(url).replace(/^["'\s<]+|["'\s>,.;:)\]]+$/g, '').trim();
    if (!s) return '';
    if (/linkedin\.com\/404/i.test(s)) return '';
    var match = s.match(/linkedin\.com\/in\/([a-zA-Z0-9._%-]+)/i);
    if (match && match[1]) return 'https://www.linkedin.com/in/' + match[1];
    var inMatch = s.match(/\/in\/([a-zA-Z0-9._%-]+)/i);
    if (inMatch && inMatch[1]) return 'https://www.linkedin.com/in/' + inMatch[1];
    return '';
  }

  function getEmployeeFromRow(row, companyFilter, linkedinColumnKey) {
    const company = findColumn(row, ['Company', 'Current Company', 'Employer', 'Organization']);
    if (companyFilter && company && company.toLowerCase().indexOf(companyFilter.toLowerCase()) === -1) return null;
    const first = findColumn(row, ['First Name', 'FirstName', 'First']);
    const last = findColumn(row, ['Last Name', 'LastName', 'Last']);
    const name = (first && last ? first + ' ' + last : '') || findColumn(row, ['Name', 'Full Name']) || 'Unknown';
    const title = findColumn(row, ['Title', 'Job Title', 'Position', 'Current Title']) || '';
    const location = findColumn(row, ['Location', 'Office', 'City', 'Geography']) || '';
    var linkedinRaw = '';
    if (linkedinColumnKey && row[linkedinColumnKey] != null) {
      var v = String(row[linkedinColumnKey]).trim();
      if (v && normalizeLinkedInUrl(v)) linkedinRaw = v;
    }
    if (!linkedinRaw) {
      linkedinRaw = findColumn(row, [
        'LinkedIn', 'LinkedIn URL', 'LinkedInURL', 'LinkedIn Url', 'Profile URL', 'Profile Link', 'LinkedIn Profile',
        'linkedin_url', 'linkedin', 'LI URL', 'Profile link', 'Person URL', 'Person Link', 'Candidate URL',
        'Candidate Link', 'LinkedIn Link', 'LI Link', 'Person Profile', 'RocketReach URL', 'RR Profile',
        'Contact URL', 'Social Link', 'LinkedIn Profile URL', 'linkedin profile'
      ]);
    }
    if (!linkedinRaw || !normalizeLinkedInUrl(linkedinRaw)) {
      var keys = Object.keys(row);
      for (var ki = 0; ki < keys.length; ki++) {
        var val = row[keys[ki]];
        if (val && typeof val === 'string' && val.trim() && normalizeLinkedInUrl(val.trim())) {
          linkedinRaw = val.trim();
          break;
        }
      }
    }
    const linkedin = normalizeLinkedInUrl(linkedinRaw || '');
    const org = findColumn(row, ['Org', 'Organization', 'Division', 'Business Unit']) || '';
    const team = findColumn(row, ['Team', 'Department', 'Group', 'Dept']) || '';
    const email = findColumn(row, ['Email', 'Email Address', 'Work Email', 'E-mail']) || '';
    const notes = findColumn(row, ['Notes', 'Note', 'Comments', 'Recruiter Notes']) || '';
    return { name: name, title: title, location: location, linkedin: linkedin, company: company, org: org, team: team, email: email, notes: notes };
  }

  function buildLocationKey(resolved) {
    if (!resolved || resolved.label === 'Remote') return normalizeBucketKey(UNKNOWN_LOCATION.label) + '|' + UNKNOWN_LOCATION.lat.toFixed(2) + '|' + UNKNOWN_LOCATION.lng.toFixed(2);
    var lat = resolved.lat != null ? Number(resolved.lat) : UNKNOWN_LOCATION.lat;
    var lng = resolved.lng != null ? Number(resolved.lng) : UNKNOWN_LOCATION.lng;
    var label = (resolved.label || UNKNOWN_LOCATION.label);
    return normalizeBucketKey(label) + '|' + lat.toFixed(2) + '|' + lng.toFixed(2);
  }

  function buildByLocation(employees) {
    const byLocation = {};
    for (let i = 0; i < employees.length; i++) {
      const emp = employees[i];
      const resolved = resolveLocation(emp.location);
      const fallback = { lat: UNKNOWN_LOCATION.lat, lng: UNKNOWN_LOCATION.lng, label: (emp.location && emp.location.trim()) ? emp.location + ' (Hawaii)' : UNKNOWN_LOCATION.label };
      const resolvedOrFallback = resolved || fallback;
      const region = (resolved && resolved.cityKey) ? getRegionForCityKey(resolved.cityKey) : null;
      const key = region ? ('region:' + region.id) : buildLocationKey(resolvedOrFallback);
      if (!byLocation[key]) {
        var rawLabel = (resolved && resolved.label) || (emp.location && emp.location.trim()) || UNKNOWN_LOCATION.label;
        var displayLabel = region ? region.label : formatBucketLabelForDisplay(normalizeBucketKey(rawLabel));
        byLocation[key] = {
          label: displayLabel,
          lat: region ? region.lat : ((resolved && resolved.lat != null) ? Number(resolved.lat) : UNKNOWN_LOCATION.lat),
          lng: region ? region.lng : ((resolved && resolved.lng != null) ? Number(resolved.lng) : UNKNOWN_LOCATION.lng),
          employees: [],
        };
      }
      byLocation[key].employees.push(emp);
    }
    return byLocation;
  }

  function buildDepartmentsForEmployees(employees) {
    const depts = {};
    for (let i = 0; i < employees.length; i++) {
      const emp = employees[i];
      const dept = inferDepartment(emp.title);
      const tier = inferTier(emp.title);
      if (!depts[dept]) depts[dept] = { total: 0, hierarchy: {} };
      const tierStr = String(tier);
      if (!depts[dept].hierarchy[tierStr]) depts[dept].hierarchy[tierStr] = { level: tierLevelNames[tier], employees: [] };
      depts[dept].hierarchy[tierStr].employees.push({ name: emp.name, title: emp.title, location: emp.location, linkedin: emp.linkedin });
      depts[dept].total++;
    }
    const tierOrder = ['0','1','2','3','4','5','6','7','8','9'];
    const deptNames = Object.keys(depts);
    for (let d = 0; d < deptNames.length; d++) {
      const sorted = {};
      for (let t = 0; t < tierOrder.length; t++) if (depts[deptNames[d]].hierarchy[tierOrder[t]]) sorted[tierOrder[t]] = depts[deptNames[d]].hierarchy[tierOrder[t]];
      depts[deptNames[d]].hierarchy = sorted;
    }
    return depts;
  }

  /** Roll up specific org/team names into larger job functions for cleaner grouping. Keys normalized. */
  const ROLLUP_ORG = {
    'corporate communication & external affairs': 'g&a',
    'corporate communications': 'g&a',
    'external affairs': 'g&a',
    'communications': 'g&a',
    'corporate affairs': 'g&a',
    'government affairs': 'g&a',
    'public affairs': 'g&a',
    'investor relations': 'g&a',
    'internal communications': 'g&a',
  };
  const INTERN_TITLE_PATTERN = /\b(intern|internship|undergraduate student researcher|student researcher|graduate research assistant|research intern|co-op|coop)\b/i;

  /** Flat employee with org, team (from CSV or inferred from title), and seniority. All bucket values normalized for grouping. */
  function toFlatEmployee(emp) {
    const teamFromData = (emp.team && String(emp.team).trim()) || '';
    const orgFromData = (emp.org && String(emp.org).trim()) || '';
    var teamRaw = teamFromData || inferDepartment(emp.title) || extractFromTitle(emp.title) || 'Other';
    if (INTERN_TITLE_PATTERN.test(emp.title || '') || INTERN_TITLE_PATTERN.test(teamRaw)) teamRaw = 'Intern';
    var orgRaw = orgFromData || inferOrgFromTeam(teamRaw) || teamRaw;
    var orgNorm = normalizeBucketKey(orgRaw);
    if (ROLLUP_ORG[orgNorm]) orgRaw = ROLLUP_ORG[orgNorm];
    const tier = inferTier(emp.title);
    const seniorityRaw = tierLevelNames[tier] || 'Individual contributor';
    return {
      name: emp.name,
      title: emp.title || '',
      location: (emp.location && String(emp.location).trim()) ? emp.location : '',
      linkedin: emp.linkedin || '',
      company: emp.company || '',
      org: normalizeBucketKey(orgRaw),
      team: normalizeBucketKey(teamRaw),
      seniority: normalizeBucketKey(seniorityRaw),
      tier: tier,
      email: (emp.email && String(emp.email).trim()) ? emp.email.trim() : '',
      notes: (emp.notes && String(emp.notes).trim()) ? emp.notes.trim() : '',
    };
  }

  /** For profiles without CSV row: get org and team from title/headline (data-driven). Returns normalized bucket keys. Applies same rollups as toFlatEmployee. */
  function getOrgAndTeamFromTitle(title) {
    if (!title || typeof title !== 'string') return { org: 'other', team: 'other' };
    const t = title.trim();
    var team = inferDepartment(t) || extractFromTitle(t) || 'Other';
    if (INTERN_TITLE_PATTERN.test(t) || INTERN_TITLE_PATTERN.test(team)) team = 'Intern';
    var org = inferOrgFromTeam(team) || team;
    var orgNorm = normalizeBucketKey(org);
    if (ROLLUP_ORG[orgNorm]) org = ROLLUP_ORG[orgNorm];
    return { org: normalizeBucketKey(org), team: normalizeBucketKey(team) };
  }

  function inferCompanyName(employees, companyFilter) {
    if (companyFilter && String(companyFilter).trim()) return String(companyFilter).trim();
    if (!employees || !employees.length) return 'Company';
    const counts = {};
    let maxCount = 0;
    let best = '';
    for (let i = 0; i < employees.length; i++) {
      const c = (employees[i].company || '').trim();
      if (!c) continue;
      counts[c] = (counts[c] || 0) + 1;
      if (counts[c] > maxCount) {
        maxCount = counts[c];
        best = c;
      }
    }
    return best || 'Company';
  }

  function detectLinkedInColumn(rows) {
    for (var r = 0; r < Math.min(rows.length, 10); r++) {
      var row = rows[r];
      var keys = Object.keys(row);
      for (var k = 0; k < keys.length; k++) {
        var val = row[keys[k]];
        if (val && typeof val === 'string' && val.trim() && normalizeLinkedInUrl(val.trim())) return keys[k];
      }
    }
    return null;
  }

  function processCSV(csvText, companyFilter) {
    const rows = parseCSV(csvText);
    var linkedinColumnKey = detectLinkedInColumn(rows);
    const employees = [];
    for (let i = 0; i < rows.length; i++) {
      const emp = getEmployeeFromRow(rows[i], companyFilter, linkedinColumnKey);
      if (emp && emp.name && emp.name !== 'Unknown') employees.push(emp);
    }
    const companyName = inferCompanyName(employees, companyFilter);
    const employeesFlat = employees.map(toFlatEmployee);
    const byLocation = buildByLocation(employees);
    const locationKeys = Object.keys(byLocation);
    const locations = [];
    for (let i = 0; i < locationKeys.length; i++) {
      const key = locationKeys[i];
      const data = byLocation[key];
      if (!data || !data.employees) continue;
      var lat = (data.lat != null && Number(data.lat) === data.lat) ? data.lat : UNKNOWN_LOCATION.lat;
      var lng = (data.lng != null && Number(data.lng) === data.lng) ? data.lng : UNKNOWN_LOCATION.lng;
      locations.push({
        key: key,
        label: (data.label != null && data.label !== '') ? data.label : UNKNOWN_LOCATION.label,
        lat: lat,
        lng: lng,
        count: data.employees.length,
        departments: buildDepartmentsForEmployees(data.employees),
      });
    }
    locations.sort(function (a, b) { return b.count - a.count; });
    return {
      companyName: companyName,
      totalEmployees: employees.length,
      employeesFlat: employeesFlat,
      locations: locations,
      tierLevelNames: tierLevelNames,
      departmentColors: departmentColors,
    };
  }

  global.TalentMapParser = {
    processCSV: processCSV,
    tierLevelNames: tierLevelNames,
    departmentColors: departmentColors,
    toFlatEmployee: toFlatEmployee,
    inferDepartment: inferDepartment,
    inferTier: inferTier,
    getOrgAndTeamFromTitle: getOrgAndTeamFromTitle,
    inferOrgFromTeam: inferOrgFromTeam,
    extractFromTitle: extractFromTitle,
    normalizeBucketKey: normalizeBucketKey,
    formatBucketLabelForDisplay: formatBucketLabelForDisplay,
  };
})(typeof window !== 'undefined' ? window : this);
