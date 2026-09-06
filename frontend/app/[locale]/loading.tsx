export default function Loading() {
  return (
    <div style={{ minHeight: "60vh" }} aria-busy="true">
      <div className="fixed inset-x-0 top-16 z-40 h-0.5 overflow-hidden">
        <div className="loading-bar h-full w-1/3 bg-ink" />
      </div>
    </div>
  );
}
