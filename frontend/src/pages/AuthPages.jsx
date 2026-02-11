// ... imports remain the same, adding useLocation
import React, { useState } from 'react';
import { useNavigate, Link, useLocation } from 'react-router-dom';
import { useAuth } from '../context/AuthContext';
import { AlertCircle, ArrowRight, Loader2, KeyRound } from 'lucide-react';

export const LoginPage = () => {
    const [mobile, setMobile] = useState('');
    const [password, setPassword] = useState('');
    const [error, setError] = useState('');
    const [loading, setLoading] = useState(false);
    const { login } = useAuth();
    const navigate = useNavigate();

    const handleSubmit = async (e) => {
        e.preventDefault();
        setLoading(true);
        setError('');

        const result = await login(mobile, password);
        setLoading(false);

        if (result.success) {
            navigate('/dashboard');
        } else {
            setError(result.error);
        }
    };

    return (
        <AuthLayout title="Welcome Back">
            <form onSubmit={handleSubmit} className="space-y-4">
                {error && (
                    <div className="bg-[rgba(239,68,68,0.1)] text-[var(--color-error)] p-3 rounded-md text-sm flex items-center gap-2">
                        <AlertCircle size={16} /> {error}
                    </div>
                )}

                <div>
                    <label className="block text-sm font-medium mb-1 text-[var(--color-text-muted)]">Mobile Number</label>
                    <input
                        type="text"
                        className="input"
                        value={mobile}
                        onChange={(e) => setMobile(e.target.value)}
                        required
                        placeholder="9876543210"
                        pattern="[0-9]{10}"
                    />
                </div>

                <div>
                    <label className="block text-sm font-medium mb-1 text-[var(--color-text-muted)]">Password</label>
                    <input
                        type="password"
                        className="input"
                        value={password}
                        onChange={(e) => setPassword(e.target.value)}
                        required
                        placeholder="••••••••"
                    />
                </div>

                <button type="submit" className="btn btn-primary w-full mt-4" disabled={loading}>
                    {loading ? <Loader2 className="animate-spin" /> : 'Login'} <ArrowRight size={16} className="ml-2" />
                </button>

                <p className="text-center text-sm text-[var(--color-text-muted)] mt-4">
                    Don't have an account? <Link to="/register" className="text-[var(--color-primary)] hover:underline">Register</Link>
                </p>
                <p className="text-center text-sm text-[var(--color-text-muted)]">
                    Need to verify OTP? <Link to="/verify-otp" className="text-[var(--color-primary)] hover:underline">Verify</Link>
                </p>
            </form>
        </AuthLayout>
    );
};

export const RegisterPage = () => {
    const [name, setName] = useState('');
    const [mobile, setMobile] = useState('');
    const [password, setPassword] = useState('');
    const [error, setError] = useState('');
    const [loading, setLoading] = useState(false);
    const { register } = useAuth();
    const navigate = useNavigate();

    const handleSubmit = async (e) => {
        e.preventDefault();
        setLoading(true);
        setError('');

        const result = await register(name, mobile, password);
        setLoading(false);

        if (result.success) {
            // Redirect to verify OTP page, passing mobile number
            navigate('/verify-otp', { state: { mobile } });
        } else {
            setError(result.error);
        }
    };

    return (
        <AuthLayout title="Create Account">
            <form onSubmit={handleSubmit} className="space-y-4">
                {error && (
                    <div className="bg-[rgba(239,68,68,0.1)] text-[var(--color-error)] p-3 rounded-md text-sm flex items-center gap-2">
                        <AlertCircle size={16} /> {error}
                    </div>
                )}

                <div>
                    <label className="block text-sm font-medium mb-1 text-[var(--color-text-muted)]">Full Name</label>
                    <input
                        type="text"
                        className="input"
                        value={name}
                        onChange={(e) => setName(e.target.value)}
                        required
                        placeholder="John Doe"
                    />
                </div>

                <div>
                    <label className="block text-sm font-medium mb-1 text-[var(--color-text-muted)]">Mobile Number</label>
                    <input
                        type="text"
                        className="input"
                        value={mobile}
                        onChange={(e) => setMobile(e.target.value)}
                        required
                        placeholder="9876543210"
                        pattern="[0-9]{10}"
                    />
                </div>

                <div>
                    <label className="block text-sm font-medium mb-1 text-[var(--color-text-muted)]">Password</label>
                    <input
                        type="password"
                        className="input"
                        value={password}
                        onChange={(e) => setPassword(e.target.value)}
                        required
                        placeholder="••••••••"
                        minLength={8}
                    />
                </div>

                <button type="submit" className="btn btn-primary w-full mt-4" disabled={loading}>
                    {loading ? <Loader2 className="animate-spin" /> : 'Register'}
                </button>

                <p className="text-center text-sm text-[var(--color-text-muted)] mt-4">
                    Already have an account? <Link to="/login" className="text-[var(--color-primary)] hover:underline">Login</Link>
                </p>
            </form>
        </AuthLayout>
    );
};

export const VerifyOtpPage = () => {
    const location = useLocation();
    const [mobile, setMobile] = useState(location.state?.mobile || '');
    const [otp, setOtp] = useState('');
    const [error, setError] = useState('');
    const [loading, setLoading] = useState(false);
    const { verifyOtp } = useAuth();
    const navigate = useNavigate();

    const handleSubmit = async (e) => {
        e.preventDefault();
        setLoading(true);
        setError('');

        const result = await verifyOtp(mobile, otp);
        setLoading(false);

        if (result.success) {
            navigate('/login');
        } else {
            setError(result.error);
        }
    };

    return (
        <AuthLayout title="Verify OTP">
            <p className="text-center text-[var(--color-text-muted)] mb-6 text-sm">
                Enter the OTP sent to your mobile number.
            </p>
            <form onSubmit={handleSubmit} className="space-y-4">
                {error && (
                    <div className="bg-[rgba(239,68,68,0.1)] text-[var(--color-error)] p-3 rounded-md text-sm flex items-center gap-2">
                        <AlertCircle size={16} /> {error}
                    </div>
                )}

                <div>
                    <label className="block text-sm font-medium mb-1 text-[var(--color-text-muted)]">Mobile Number</label>
                    <input
                        type="text"
                        className="input"
                        value={mobile}
                        onChange={(e) => setMobile(e.target.value)}
                        required
                        placeholder="9876543210"
                        pattern="[0-9]{10}"
                    />
                </div>

                <div>
                    <label className="block text-sm font-medium mb-1 text-[var(--color-text-muted)]">OTP</label>
                    <input
                        type="text"
                        className="input tracking-[0.5em] text-center font-mono text-lg"
                        value={otp}
                        onChange={(e) => setOtp(e.target.value)}
                        required
                        placeholder="XXXXXX"
                        maxLength={6}
                    />
                </div>

                <button type="submit" className="btn btn-primary w-full mt-4" disabled={loading}>
                    {loading ? <Loader2 className="animate-spin" /> : 'Verify OTP'} <KeyRound size={16} className="ml-2" />
                </button>
            </form>
        </AuthLayout>
    );
};

const AuthLayout = ({ children, title }) => (
    <div className="min-h-screen flex items-center justify-center bg-[var(--color-bg)] p-4">
        <div className="card w-full max-w-md">
            <div className="text-center mb-8">
                <h1 className="text-2xl font-bold">{title}</h1>
                <p className="text-[var(--color-text-muted)]">Focus Tracker</p>
            </div>
            {children}
        </div>
    </div>
);
