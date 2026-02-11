
import React, { createContext, useState, useEffect, useContext } from 'react';
import { api } from '../api/client';

const AuthContext = createContext(null);

export const AuthProvider = ({ children }) => {
    const [user, setUser] = useState(null);
    const [token, setToken] = useState(localStorage.getItem('token'));
    const [loading, setLoading] = useState(true);

    useEffect(() => {
        const initAuth = async () => {
            const storedToken = localStorage.getItem('token');
            if (storedToken) {
                setToken(storedToken);
                try {
                    // Verify token and get fresh user data
                    const response = await api.get('/users/me');
                    setUser(response.data.data);
                } catch (error) {
                    console.error("Session verification failed:", error);
                    logout();
                }
            }
            setLoading(false);
        };
        initAuth();
    }, []);

    const login = async (mobile, password) => {
        try {
            const response = await api.post('/auth/login', { mobile, password });
            const { token, user } = response.data.data;

            localStorage.setItem('token', token);
            localStorage.setItem('user', JSON.stringify(user));

            setToken(token);
            setUser(user);
            return { success: true };
        } catch (error) {
            console.error("Login error:", error);
            return {
                success: false,
                error: error.response?.data?.error || 'Login failed'
            };
        }
    };

    const register = async (name, mobile, password) => {
        try {
            const response = await api.post('/auth/register', { name, mobile, password });
            // Backend returns { message, mobile, otp (dev only) }
            // We return success so UI can redirect to OTP page
            return { success: true, data: response.data.data };
        } catch (error) {
            console.error("Registration error:", error);
            return {
                success: false,
                error: error.response?.data?.error || 'Registration failed'
            };
        }
    };

    const verifyOtp = async (mobile, otp) => {
        try {
            const response = await api.post('/auth/verify-otp', { mobile, otp });
            return { success: true, data: response.data.data };
        } catch (error) {
            console.error("OTP Verification error:", error);
            return {
                success: false,
                error: error.response?.data?.error || 'Invalid OTP'
            };
        }
    }

    const updateUserMode = async (mode) => {
        try {
            const response = await api.post('/users/mode', { mode });
            const updatedUser = response.data.data;
            setUser(updatedUser);
            localStorage.setItem('user', JSON.stringify(updatedUser));
            return { success: true };
        } catch (error) {
            console.error("Update Mode error:", error);
            return {
                success: false,
                error: error.response?.data?.error || 'Failed to update mode'
            };
        }
    };

    const updateNominee = async (name, mobile, relation) => {
        try {
            const response = await api.post('/users/nominee', { name, mobile, relation });
            const updatedUser = response.data.data;
            setUser(updatedUser);
            localStorage.setItem('user', JSON.stringify(updatedUser));
            return { success: true };
        } catch (error) {
            console.error("Update Nominee error:", error);
            return {
                success: false,
                error: error.response?.data?.error || 'Failed to update nominee'
            };
        }
    };

    const logout = () => {
        localStorage.removeItem('token');
        localStorage.removeItem('user');
        setToken(null);
        setUser(null);
    };

    return (
        <AuthContext.Provider value={{ user, token, login, logout, register, verifyOtp, updateUserMode, updateNominee, loading }}>
            {!loading && children}
        </AuthContext.Provider>
    );
};

export const useAuth = () => useContext(AuthContext);
