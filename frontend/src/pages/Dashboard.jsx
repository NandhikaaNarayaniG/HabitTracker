
import React, { useState, useEffect } from 'react';
import { useAuth } from '../context/AuthContext';
import { api } from '../api/client';
import ChatWidget from '../components/ChatWidget';
import { Play, Square, Clock, Flame, ShieldAlert, LogOut } from 'lucide-react';

const Dashboard = () => {
    const { user, logout } = useAuth();
    const [mode, setMode] = useState('focusive'); // focusive | monitored
    const [isActive, setIsActive] = useState(false);
    const [timer, setTimer] = useState(0);
    const [sessionId, setSessionId] = useState(null);
    const [streak, setStreak] = useState(0);

    // Load streak on mount
    useEffect(() => {
        fetchStreak();
    }, []);

    // Timer logic
    useEffect(() => {
        let interval = null;
        if (isActive) {
            interval = setInterval(() => {
                setTimer((prev) => prev + 1);
            }, 1000);
        } else if (!isActive && timer !== 0) {
            clearInterval(interval);
        }
        return () => clearInterval(interval);
    }, [isActive, timer]);

    const fetchStreak = async () => {
        try {
            const res = await api.get('/streak');
            setStreak(res.data.data.current_streak);
        } catch (err) {
            console.error("Failed to fetch streak", err);
        }
    };

    const startSession = async () => {
        try {
            // In a real app, we'd handle nominee selection for monitored mode
            const payload = mode === 'monitored' ? { nominee_id: user.nominee_id } : {};
            const res = await api.post('/sessions', payload);
            setSessionId(res.data.data.id);
            setIsActive(true);
            setTimer(0);
        } catch (err) {
            alert("Failed to start session: " + (err.response?.data?.error || err.message));
        }
    };

    const endSession = async (type) => { // type: 'complete' | 'fail'
        if (!sessionId) return;
        try {
            await api.post(`/sessions/${sessionId}/${type}`);
            setIsActive(false);
            setSessionId(null);
            if (type === 'complete') fetchStreak();
            alert(type === 'complete' ? "Session Completed! Great job." : "Session Failed. Keep trying!");
            setTimer(0);
        } catch (err) {
            console.error("Failed to end session", err);
        }
    };

    const formatTime = (seconds) => {
        const mins = Math.floor(seconds / 60);
        const secs = seconds % 60;
        return `${mins.toString().padStart(2, '0')}:${secs.toString().padStart(2, '0')}`;
    };

    return (
        <div className="min-h-screen bg-[var(--color-bg)] text-[var(--color-text)] p-4 md:p-8">
            {/* Header */}
            <header className="flex justify-between items-center mb-12">
                <h1 className="text-2xl font-bold tracking-tight">Dashboard</h1>
                <div className="flex items-center gap-4">
                    <div className="flex items-center gap-2 text-[var(--color-primary)] bg-[var(--color-surface)] px-4 py-2 rounded-full">
                        <Flame size={20} />
                        <span className="font-bold">{streak} Day Streak</span>
                    </div>
                    <button onClick={logout} className="btn btn-outline border-none hover:bg-[var(--color-surface)]">
                        <LogOut size={20} />
                    </button>
                </div>
            </header>

            {/* Main Content */}
            <main className="max-w-4xl mx-auto">
                <div className="grid md:grid-cols-2 gap-8">

                    {/* Timer Card */}
                    <div className="card text-center py-12">
                        <div className="flex justify-center gap-4 mb-8">
                            <button
                                onClick={() => setMode('focusive')}
                                className={`btn ${mode === 'focusive' ? 'btn-primary' : 'btn-outline'} rounded-full px-6`}
                                disabled={isActive}
                            >
                                Focusive
                            </button>
                            <button
                                onClick={() => setMode('monitored')}
                                className={`btn ${mode === 'monitored' ? 'btn-primary' : 'btn-outline'} rounded-full px-6`}
                                disabled={isActive}
                            >
                                Monitored
                            </button>
                        </div>

                        <div className="text-8xl font-black font-mono mb-8 tracking-tighter">
                            {formatTime(timer)}
                        </div>

                        <div className="flex justify-center gap-4">
                            {!isActive ? (
                                <button onClick={startSession} className="btn btn-primary rounded-full w-16 h-16 flex items-center justify-center">
                                    <Play size={32} fill="white" />
                                </button>
                            ) : (
                                <>
                                    <button onClick={() => endSession('complete')} className="btn bg-[var(--color-success)] hover:bg-green-600 text-white rounded-full w-16 h-16 flex items-center justify-center">
                                        <Square size={32} fill="white" />
                                    </button>
                                    <button onClick={() => endSession('fail')} className="btn bg-[var(--color-error)] hover:bg-red-600 text-white rounded-full w-16 h-16 flex items-center justify-center">
                                        <ShieldAlert size={32} />
                                    </button>
                                </>
                            )}
                        </div>

                        <p className="mt-8 text-[var(--color-text-muted)]">
                            {mode === 'monitored'
                                ? "Accountability Mode: Your nominee will be notified if you fail."
                                : "Focus Mode: Just you and your goal."}
                        </p>
                    </div>

                    {/* Stats / Info */}
                    <div className="flex flex-col gap-6">
                        <div className="card flex-1">
                            <h3 className="font-bold mb-4 flex items-center gap-2">
                                <Clock size={20} className="text-[var(--color-primary)]" /> Recent Activity
                            </h3>
                            <div className="space-y-4">
                                <div className="flex justify-between text-sm p-3 bg-[var(--color-bg)] rounded-md">
                                    <span>Deep Work Session</span>
                                    <span className="text-[var(--color-text-muted)]">25 mins</span>
                                </div>
                                <div className="flex justify-between text-sm p-3 bg-[var(--color-bg)] rounded-md">
                                    <span>Planning</span>
                                    <span className="text-[var(--color-text-muted)]">10 mins</span>
                                </div>
                                {/* Placeholder for list */}
                                <p className="text-xs text-[var(--color-text-muted)] text-center mt-4">No more recent activity</p>
                            </div>
                        </div>

                        <div className="card bg-gradient-to-br from-[var(--color-surface)] to-[var(--color-bg)] border-[var(--color-primary)] border-opacity-20">
                            <h3 className="font-bold mb-2">Quote of the Day</h3>
                            <p className="italic text-[var(--color-text-muted)]">
                                "The only way to do great work is to love what you do."
                            </p>
                        </div>
                    </div>

                </div>
            </main>

            <ChatWidget />
        </div>
    );
};

export default Dashboard;
