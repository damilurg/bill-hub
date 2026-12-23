import type { ProviderId, ReceiptCategory } from '../lib';

export type ProviderBadgeKind =
  | 'water'
  | 'heat'
  | 'gas'
  | 'electricity'
  | 'tazalyk'
  | 'mydom'
  | 'internet'
  | 'tszh'
  | 'other';

export function detectProviderBadgeKind(
  input: string | ProviderId | ReceiptCategory | undefined | null,
): ProviderBadgeKind {
  if (!input) return 'other';
  const low = String(input).toLowerCase();
  if (low === 'water' || /(?:водоканал|холодн\w*\s+вод|хвс|водоснабж|стоки)/.test(low)) {
    return 'water';
  }
  if (low === 'heat' || /(?:теплосет|отоплен|горяч\w*\s+вод|гвс)/.test(low)) {
    return 'heat';
  }
  if (low === 'gas' || /(?:газпром|природн\w*\s+газ|\bгаз\b)/.test(low)) {
    return 'gas';
  }
  if (low === 'electricity' || /(?:нэск|бипэс|электро|свет|энергосбыт|квт)/.test(low)) {
    return 'electricity';
  }
  if (/(?:тазалык|вывоз\s+тбо|тбо|мусор)/.test(low)) {
    return 'tazalyk';
  }
  if (low === 'internet' || /(?:homeline|хоумлайн|aknet|megaline|saima|интернет)/.test(low)) {
    return 'internet';
  }
  if (low === 'mydom' || /(?:мой\s*дом|единая\s+квитанц|mydom)/.test(low)) {
    return 'mydom';
  }
  if (low === 'tszh' || /(?:тсж|лифт|содержан\w*\s+дом|домофон)/.test(low)) {
    return 'tszh';
  }
  return 'other';
}

export function ProviderBadge({
  kind,
  size = 40,
  className = '',
}: {
  kind: ProviderBadgeKind;
  size?: number;
  className?: string;
}) {
  const style = { width: size, height: size };

  switch (kind) {
    case 'water':
      return (
        <span
          className={`provider_emblem emblem_water ${className}`.trim()}
          style={style}
          aria-hidden="true"
        >
          <svg viewBox="0 0 40 40" width={size} height={size} fill="none">
            <circle cx="20" cy="20" r="19" fill="#0E4F94" />
            <circle cx="20" cy="20" r="16.2" stroke="#93C5FD" strokeWidth="1.2" opacity="0.7" />
            <path
              d="M20 9.5C20 9.5 13.5 16.9 13.5 21.8C13.5 25.4 16.4 28.2 20 28.2C23.6 28.2 26.5 25.4 26.5 21.8C26.5 16.9 20 9.5 20 9.5Z"
              fill="#FFFFFF"
            />
            <path
              d="M11 26.4C13.4 24.9 15.8 24.9 18.2 26.4C20.6 27.9 23 27.9 25.4 26.4C26.9 25.5 28.1 25.3 29.2 25.6"
              stroke="#38BDF8"
              strokeWidth="2.1"
              strokeLinecap="round"
            />
          </svg>
        </span>
      );

    case 'heat':
      return (
        <span
          className={`provider_emblem emblem_heat ${className}`.trim()}
          style={style}
          aria-hidden="true"
        >
          <svg viewBox="0 0 40 40" width={size} height={size} fill="none">
            <circle cx="20" cy="20" r="19" fill="#F4C749" />
            <path
              d="M24.5 2.1A19 19 0 0 1 20 39A9.5 9.5 0 0 1 20 20A9.5 9.5 0 0 0 24.5 2.1Z"
              fill="#1E2024"
            />
            <circle cx="20.5" cy="28.5" r="5.2" fill="#E33B2B" />
            <circle cx="15" cy="14" r="3.2" fill="#FFF7D6" opacity="0.55" />
          </svg>
        </span>
      );

    case 'tazalyk':
      return (
        <span
          className={`provider_emblem emblem_tazalyk ${className}`.trim()}
          style={style}
          aria-hidden="true"
        >
          <svg viewBox="0 0 40 40" width={size} height={size} fill="none">
            <circle cx="20" cy="20" r="19" fill="#F0F7F4" stroke="#CBE3D9" strokeWidth="1.2" />
            <path
              d="M11.5 22C11.5 16.2 15.3 11.5 20 11.5C24.7 11.5 28.5 16.2 28.5 22"
              stroke="#2457A6"
              strokeWidth="2.2"
              strokeLinecap="round"
            />
            <path
              d="M15.2 22V15.5M20 22V12.5M24.8 22V15.5"
              stroke="#2457A6"
              strokeWidth="1.8"
              strokeLinecap="round"
            />
            <path
              d="M12.5 26.5C15.5 24 18.2 24 20 26.8C21.8 24 24.5 24 27.5 26.5"
              stroke="#149A5C"
              strokeWidth="2.4"
              strokeLinecap="round"
              strokeLinejoin="round"
            />
            <path d="M13 29.8H27" stroke="#149A5C" strokeWidth="1.8" strokeLinecap="round" />
          </svg>
        </span>
      );

    case 'electricity':
      return (
        <span
          className={`provider_emblem emblem_electricity ${className}`.trim()}
          style={style}
          aria-hidden="true"
        >
          <svg viewBox="0 0 40 40" width={size} height={size} fill="none">
            <circle cx="20" cy="20" r="19" fill="#EEF2F8" stroke="#D7E0F0" strokeWidth="1.2" />
            <circle cx="20" cy="20" r="10.5" stroke="#1D4ED8" strokeWidth="2" />
            <path
              d="M21.5 12.2L15.4 20.6H20.1L18.5 27.8L24.6 19.4H19.9L21.5 12.2Z"
              fill="#DC2626"
            />
            <path
              d="M10.5 16V24M29.5 16V24"
              stroke="#1D4ED8"
              strokeWidth="2"
              strokeLinecap="round"
            />
          </svg>
        </span>
      );

    case 'gas':
      return (
        <span
          className={`provider_emblem emblem_gas ${className}`.trim()}
          style={style}
          aria-hidden="true"
        >
          <svg viewBox="0 0 40 40" width={size} height={size} fill="none">
            <circle cx="20" cy="20" r="19" fill="#E8F4FD" stroke="#C4E1F9" strokeWidth="1.2" />
            <path
              d="M20.6 9.5C20.6 9.5 26.8 14.8 26.8 21.3C26.8 25.5 23.8 28.8 19.9 28.8C16 28.8 13.2 25.7 13.2 21.8C13.2 18.6 15.1 16.2 16.4 14.8C16.2 16.9 17.2 18.1 18.2 18.4C17.9 15.1 19.2 11.7 20.6 9.5Z"
              fill="#0079C2"
            />
            <path
              d="M20 20.2C20 20.2 22.8 22.4 22.8 24.7C22.8 26.4 21.6 27.6 20 27.6C18.4 27.6 17.2 26.4 17.2 24.7C17.2 22.4 20 20.2 20 20.2Z"
              fill="#7DD3FC"
            />
          </svg>
        </span>
      );

    case 'internet':
      return (
        <span
          className={`provider_emblem emblem_internet ${className}`.trim()}
          style={style}
          aria-hidden="true"
        >
          <svg viewBox="0 0 40 40" width={size} height={size} fill="none">
            <circle cx="20" cy="20" r="19" fill="#EEF1F6" stroke="#DCE2EC" strokeWidth="1.2" />
            <text
              x="16.5"
              y="18.6"
              textAnchor="middle"
              fill="#1E293B"
              fontSize="7.4"
              fontWeight="700"
              fontFamily="system-ui, -apple-system, sans-serif"
            >
              home
            </text>
            <circle cx="28.6" cy="16.1" r="2.6" fill="#E11D48" />
            <text
              x="20"
              y="26.4"
              textAnchor="middle"
              fill="#334155"
              fontSize="7.2"
              fontWeight="600"
              fontFamily="system-ui, -apple-system, sans-serif"
            >
              line
            </text>
          </svg>
        </span>
      );

    case 'mydom':
      return (
        <span
          className={`provider_emblem emblem_mydom ${className}`.trim()}
          style={style}
          aria-hidden="true"
        >
          <svg viewBox="0 0 40 40" width={size} height={size} fill="none">
            <circle cx="20" cy="20" r="19" fill="#12B854" />
            <path
              d="M11.5 18.8L20 12L28.5 18.8"
              stroke="#FFFFFF"
              strokeWidth="2.6"
              strokeLinecap="round"
              strokeLinejoin="round"
            />
            <path
              d="M14 27V19.6L20 23.6L26 19.6V27"
              stroke="#FFFFFF"
              strokeWidth="2.5"
              strokeLinecap="round"
              strokeLinejoin="round"
            />
          </svg>
        </span>
      );

    case 'tszh':
      return (
        <span
          className={`provider_emblem emblem_tszh ${className}`.trim()}
          style={style}
          aria-hidden="true"
        >
          <svg viewBox="0 0 40 40" width={size} height={size} fill="none">
            <circle cx="20" cy="20" r="19" fill="#EEF2FF" stroke="#D5DDFC" strokeWidth="1.2" />
            <rect x="12" y="13" width="9" height="15" rx="1.6" fill="#4F46E5" />
            <rect x="21" y="17.5" width="7" height="10.5" rx="1.4" fill="#818CF8" />
            <path
              d="M15 16.5H18M15 20H18M15 23.5H18M23.5 21H25.5M23.5 24H25.5"
              stroke="#FFFFFF"
              strokeWidth="1.5"
              strokeLinecap="round"
            />
          </svg>
        </span>
      );

    default:
      return (
        <span
          className={`provider_emblem emblem_other ${className}`.trim()}
          style={style}
          aria-hidden="true"
        >
          <svg viewBox="0 0 40 40" width={size} height={size} fill="none">
            <circle cx="20" cy="20" r="19" fill="#F1F5F4" stroke="#DCE5E2" strokeWidth="1.2" />
            <rect x="13" y="11" width="14" height="18" rx="2.5" stroke="#475569" strokeWidth="2" />
            <path
              d="M16.5 16.5H23.5M16.5 20.5H23.5M16.5 24.5H20.5"
              stroke="#475569"
              strokeWidth="1.8"
              strokeLinecap="round"
            />
          </svg>
        </span>
      );
  }
}
