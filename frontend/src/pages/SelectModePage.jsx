import React, { useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { useAuth } from '../context/AuthContext';
import { Shield, Eye, Loader2, ArrowRight } from 'lucide-react';

const SelectModePage = () => {
    const { updateUserMode } = useAuth();
    const navigate = useNavigate();
    const [loading, setLoading] = useState(false);

    const handleSelect = async (mode) => {
        setLoading(true);
        const result = await updateUserMode(mode);
        setLoading(false);

        if (result.success) {
            if (mode === 'focusive') {
                navigate('/dashboard');
            } else {
                navigate('/nominee-details');
            }
        } else {
            // simpler error handling for now
            alert(result.error);
        }
    };

    return (
        <div className="min-h-screen flex items-center justify-center bg-[var(--color-bg)] p-4">
            <div className="card w-full max-w-2xl">
                <div className="text-center mb-8">
                    <h1 className="text-2xl font-bold mb-2">Choose Your Mode</h1>
                    <p className="text-[var(--color-text-muted)]">Select how you want to stay accountable.</p>
                </div>

                <div className="grid md:grid-cols-2 gap-6">
                    {/* Focusive Mode */}
                    <button
                        onClick={() => handleSelect('focusive')}
                        disabled={loading}
                        className="p-6 border border-[var(--color-border)] rounded-xl hover:border-[var(--color-primary)] hover:bg-[rgba(var(--color-primary-rgb),0.05)] transition-all text-left flex flex-col h-full group"
                    >
                        <div className="bg-[rgba(var(--color-primary-rgb),0.1)] p-3 rounded-lg w-fit mb-4 text-[var(--color-primary)]">
                            <Shield size={32} />
                        </div>
                        <h3 className="text-xl font-semibold mb-2">Focusive Mode</h3>
                        <p className="text-[var(--color-text-muted)] text-sm mb-4 flex-grow">
                            Self-discipline mode. Track your habits and streaks on your own. Direct access to dashboard.
                        </p>
                        <div className="flex items-center text-[var(--color-primary)] font-medium text-sm group-hover:translate-x-1 transition-transform">
                            Select Focusive <ArrowRight size={16} className="ml-1" />
                        </div>
                    </button>

                    {/* Monitored Mode */}
                    <button
                        onClick={() => handleSelect('monitored')}
                        disabled={loading}
                        className="p-6 border border-[var(--color-border)] rounded-xl hover:border-[var(--color-primary)] hover:bg-[rgba(var(--color-primary-rgb),0.05)] transition-all text-left flex flex-col h-full group"
                    >
                        <div className="bg-[rgba(var(--color-primary-rgb),0.1)] p-3 rounded-lg w-fit mb-4 text-[var(--color-primary)]">
                            <Eye size={32} />
                        </div>
                        <h3 className="text-xl font-semibold mb-2">Monitored Mode</h3>
                        <p className="text-[var(--color-text-muted)] text-sm mb-4 flex-grow">
                            Accountability mode. Appoint a nominee who will be notified if you miss your habits.
                        </p>
                        <div className="flex items-center text-[var(--color-primary)] font-medium text-sm group-hover:translate-x-1 transition-transform">
                            Select Monitored <ArrowRight size={16} className="ml-1" />
                        </div>
                    </button>
                </div>

                {loading && (
                    <div className="flex justify-center mt-8">
                        <Loader2 className="animate-spin text-[var(--color-text-muted)]" />
                    </div>
                )}
            </div>
        </div>
    );
};

export default SelectModePage;
