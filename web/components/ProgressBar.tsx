/** A labeled progress bar. The native <progress> element gives screen readers the value. */
export function ProgressBar({ value, max, label }: { value: number; max: number; label: string }) {
  return (
    <div className="progress">
      <label>
        <span>{label}</span>
        <progress value={value} max={Math.max(max, 1)}>{value} of {max}</progress>
      </label>
    </div>
  );
}
