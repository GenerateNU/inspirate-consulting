import { Link } from "react-router-dom";

// any path that doesn't match a route. "/" sends each role to their dashboard
export default function NotFound() {
  return (
    <div className="flex min-h-full w-full flex-col items-center justify-center gap-4 bg-off-white px-6 py-12 text-center">
      <h1 className="font-jakarta text-2xl font-bold text-charcoal">
        Page not found
      </h1>
      <p className="font-host text-sm text-dark-greyish-brown">
        This page doesn&apos;t exist or has moved.
      </p>
      <Link
        to="/"
        className="rounded-lg bg-dark-green px-4 py-2 font-host text-xs text-white hover:bg-dark-green/90"
      >
        Go to your dashboard
      </Link>
    </div>
  );
}
