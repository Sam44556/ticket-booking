export function LoadingSpinner() {
  return (
    <div className="loading-state flex items-center justify-center min-h-[400px]">
      <div className="loading-spinner animate-spin rounded-full h-12 w-12 border-b-2 border-blue-600" />
    </div>
  );
}
