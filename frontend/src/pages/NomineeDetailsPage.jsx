import React, { useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { useAuth } from '../context/AuthContext';
import { UserPlus, ArrowRight, Loader2, AlertCircle } from 'lucide-react';

const NomineeDetailsPage = () => {
    const { updateNominee } = useAuth();
    const navigate = useNavigate();
    const [loading, setLoading] = useState(false);
    const [error, setError] = useState('');

    const [formData, setFormData] = useState({
        name: '',
        mobile: '',
        relation: ''
    });

    const handleChange = (e) => {
        setFormData({
            ...formData,
            [e.target.name]: e.target.value
        });
    };

    const handleSubmit = async (e) => {
        e.preventDefault();
        setLoading(true);
        setError('');

        const result = await updateNominee(formData.name, formData.mobile, formData.relation);
        setLoading(false);

        if (result.success) {
            navigate('/dashboard');
        } else {
            setError(result.error);
        }
    };

    return (
        <div className="min-h-screen flex items-center justify-center bg-[var(--color-bg)] p-4">
            <div className="card w-full max-w-md">
                <div className="text-center mb-8">
                    <div className="inline-flex items-center justify-center w-12 h-12 rounded-full bg-[rgba(var(--color-primary-rgb),0.1)] text-[var(--color-primary)] mb-4">
                        <UserPlus size={24} />
                    </div>
                    <h1 className="text-2xl font-bold">Nominee Details</h1>
                    <p className="text-[var(--color-text-muted)]">Who should we notify if you miss your goals?</p>
                </div>

                <form onSubmit={handleSubmit} className="space-y-4">
                    {error && (
                        <div className="bg-[rgba(239,68,68,0.1)] text-[var(--color-error)] p-3 rounded-md text-sm flex items-center gap-2">
                            <AlertCircle size={16} /> {error}
                        </div>
                    )}

                    <div>
                        <label className="block text-sm font-medium mb-1 text-[var(--color-text-muted)]">Nominee Name</label>
                        <input
                            type="text"
                            name="name"
                            className="input"
                            value={formData.name}
                            onChange={handleChange}
                            required
                            placeholder="e.g. Mom, Best Friend"
                        />
                    </div>

                    <div>
                        <label className="block text-sm font-medium mb-1 text-[var(--color-text-muted)]">Mobile Number</label>
                        <input
                            type="text"
                            name="mobile"
                            className="input"
                            value={formData.mobile}
                            onChange={handleChange}
                            required
                            placeholder="9876543210"
                            pattern="[0-9]{10}"
                        />
                    </div>

                    <div>
                        <label className="block text-sm font-medium mb-1 text-[var(--color-text-muted)]">Relationship</label>
                        <select
                            name="relation"
                            className="input"
                            value={formData.relation}
                            onChange={handleChange}
                            required
                        >
                            <option value="" disabled>Select Relationship</option>
                            <option value="Parent">Parent</option>
                            <option value="Sibling">Sibling</option>
                            <option value="Friend">Friend</option>
                            <option value="Partner">Partner</option>
                            <option value="Mentor">Mentor</option>
                            <option value="Other">Other</option>
                        </select>
                    </div>

                    <button type="submit" className="btn btn-primary w-full mt-6" disabled={loading}>
                        {loading ? <Loader2 className="animate-spin" /> : 'Complete Setup'} <ArrowRight size={16} className="ml-2" />
                    </button>
                </form>
            </div>
        </div>
    );
};

export default NomineeDetailsPage;
