
export interface ScanResult {
  original_url: string;
  final_url: string;
  verdict: 'SAFE' | 'MALICIOUS' | 'SUSPICIOUS' | 'UNKNOWN';
  risk_score: number;
  scan_count: number;
  typosquatting_check: TyposquattingCheck;
  gsb_data: GSBData;
  vt_data: VTData;
}

export interface TyposquattingCheck {
  is_typosquatting: boolean;
  similarity_score: number;
  matched_institution: MatchedInstitution | null;
}

export interface MatchedInstitution {
  name: string;
  website: string;
  logo_url: string;
}

export interface GSBData {
  is_safe: boolean;
  threats: string[];
}

export interface VTData {
  positives: number;
  total: number;
}
