export default function Loading() {
  // A full screen tall, so the footer is pushed below the fold while the page
  // streams in. At 60vh it sat inside the first viewport and jumped down when
  // the real content arrived (a 0.32 layout shift).
  return (
    <div style={{ minHeight: "100svh" }} aria-busy="true">
      <div className="fixed inset-x-0 top-16 z-40 h-0.5 overflow-hidden">
        <div className="loading-bar h-full w-1/3 bg-ink" />
      </div>
    </div>
  );
}
