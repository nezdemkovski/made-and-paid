function Star({ x, y, size = 1 }: { x: number; y: number; size?: number }) {
  return (
    <path
      transform={`translate(${x} ${y}) scale(${size})`}
      stroke="var(--ink)"
      strokeWidth="4"
      fill="var(--paper)"
      d="M0 -32Q4 -5 26 0Q4 5 0 32Q-5 5 -26 0Q-5 -5 0 -32Z"
    />
  );
}

export function Poster() {
  return (
    <svg viewBox="0 0 360 470" aria-hidden="true" fill="var(--ink)">
      <rect x="7" y="12" width="350" height="453" rx="5" />
      <rect
        x="4"
        y="4"
        width="350"
        height="453"
        rx="5"
        stroke="var(--ink)"
        strokeWidth="4"
        fill="var(--paper)"
      />
      <path d="M18 18H340V443H18Z" />
      <g fontWeight="800" letterSpacing="-5" fill="var(--paper)">
        <text x="34" y="91" fontSize="81">
          NIGHT
        </text>
        <text x="34" y="159" fontSize="85">
          RUN
        </text>
      </g>
      <circle cx="241" cy="225" r="85" fill="var(--vermilion)" />
      <circle cx="274" cy="206" r="15" fill="var(--gold)" />
      <Star x={111} y={224} />
      <Star x={74} y={258} size={0.43} />
      <g stroke="var(--ink)" strokeWidth="4">
        <path d="M18 326L161 245L231 301L340 249V396H18Z" fill="var(--lilac)" />
        <path d="M18 350L93 306L212 348L340 307V400H18Z" fill="var(--mint)" />
        <path d="M181 400Q306 348 165 345T139 286C1 341 365 326 75 400Z" fill="var(--gold)" />
      </g>
      <path d="M37 422H154M204 422H321" stroke="var(--paper)" strokeWidth="4" />
      <Star x={179} y={422} size={0.53} />
    </svg>
  );
}
