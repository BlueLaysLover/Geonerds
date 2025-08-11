"use client";

export default function LoginPage() {
  const handleGoogleLogin = () => {
    // Handle Google OAuth login
    console.log("Google login initiated");
  };

  const handleTwitterLogin = () => {
    // Handle Twitter OAuth login
    console.log("Twitter login initiated");
  };

  return (
    <div className="min-h-screen bg-[#2c2e31] text-[#646669] flex items-center justify-center font-mono">
      {/* Background pattern */}
      <div className="absolute inset-0 opacity-5">
        <div className="w-full h-full bg-gradient-to-br from-[#e2b714] via-transparent to-[#e2b714]"></div>
      </div>

      {/* Main container */}
      <div className="relative z-10 w-full max-w-md p-8">
        {/* Logo/Brand */}
        <div className="text-center mb-12">
          <h1 className="text-4xl font-bold text-[#e2b714] mb-2">
            Geo<span className="text-[#646669]">Nerds</span>
          </h1>
          <div className="w-16 h-0.5 bg-[#e2b714] mx-auto opacity-60"></div>
        </div>

        {/* Welcome text */}
        <div className="text-center mb-12">
          <h2 className="text-xl text-[#d1d5db] mb-2">Welcome!(back)</h2>
          <p className="text-[#646669] text-sm">
            sign in to continue your journey
          </p>
        </div>

        {/* Social login buttons */}
        <div className="space-y-4">
          <button
            onClick={handleGoogleLogin}
            className="w-full bg-[#323537] border border-[#464852] text-[#d1d5db] py-4 rounded-lg hover:bg-[#3a3c3f] hover:border-[#e2b714] transition-all duration-200 flex items-center justify-center gap-3 group">
            <svg
              className="w-5 h-5 group-hover:text-[#e2b714] transition-colors"
              viewBox="0 0 24 24"
              fill="currentColor">
              <path d="M22.56 12.25c0-.78-.07-1.53-.2-2.25H12v4.26h5.92c-.26 1.37-1.04 2.53-2.21 3.31v2.77h3.57c2.08-1.92 3.28-4.74 3.28-8.09z" />
              <path d="M12 23c2.97 0 5.46-.98 7.28-2.66l-3.57-2.77c-.98.66-2.23 1.06-3.71 1.06-2.86 0-5.29-1.93-6.16-4.53H2.18v2.84C3.99 20.53 7.7 23 12 23z" />
              <path d="M5.84 14.09c-.22-.66-.35-1.36-.35-2.09s.13-1.43.35-2.09V7.07H2.18C1.43 8.55 1 10.22 1 12s.43 3.45 1.18 4.93l2.85-2.22.81-.62z" />
              <path d="M12 5.38c1.62 0 3.06.56 4.21 1.64l3.15-3.15C17.45 2.09 14.97 1 12 1 7.7 1 3.99 3.47 2.18 7.07l3.66 2.84c.87-2.6 3.3-4.53 6.16-4.53z" />
            </svg>
            <span className="font-medium">continue with google</span>
          </button>

          <button
            onClick={handleTwitterLogin}
            className="w-full bg-[#323537] border border-[#464852] text-[#d1d5db] py-4 rounded-lg hover:bg-[#3a3c3f] hover:border-[#e2b714] transition-all duration-200 flex items-center justify-center gap-3 group">
            <svg
              className="w-5 h-5 group-hover:text-[#e2b714] transition-colors"
              fill="currentColor"
              viewBox="0 0 24 24">
              <path d="M18.244 2.25h3.308l-7.227 8.26 8.502 11.24H16.17l-5.214-6.817L4.99 21.75H1.68l7.73-8.835L1.254 2.25H8.08l4.713 6.231zm-1.161 17.52h1.833L7.084 4.126H5.117z" />
            </svg>
            <span className="font-medium">continue with twitter</span>
          </button>
        </div>

        {/* Footer text */}
        <div className="text-center mt-10 text-sm text-[#646669]">
          by continuing, you agree to our{" "}
          <button className="text-[#e2b714] hover:underline">
            terms of service
          </button>{" "}
          and{" "}
          <button className="text-[#e2b714] hover:underline">
            privacy policy
          </button>
        </div>
      </div>
    </div>
  );
}
