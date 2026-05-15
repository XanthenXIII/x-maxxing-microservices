import AsyncStorage from "@react-native-async-storage/async-storage";
import { router } from "expo-router";
import { Alert } from "react-native";
import React, {
  createContext,
  PropsWithChildren,
  useEffect,
  useState,
} from "react";
import * as Crypto from "expo-crypto";

// Base API URL from environment
const API_BASE_URL = process.env.EXPO_PUBLIC_XM_URL || "http://localhost:3000";
console.log("🌐 API Base URL:", API_BASE_URL);

export async function generateSHA512Hash(data: string): Promise<string> {
  const digest = await Crypto.digestStringAsync(
    Crypto.CryptoDigestAlgorithm.SHA512,
    data
  );
  return digest;
}

type Authstate = {
  isLoggedIn: boolean;
  logIn: (username: string, password: string) => Promise<void | string>;
  logOut: () => void;
  createUser: (
    username: string,
    email: string,
    password: string
  ) => Promise<void | string>;
  isReady: boolean;
  token: string;
  loggedInUser: string;
  loggedInUserId: number;
  loggedInUserEmail: string;
};

const authStorageKey = "auth-key";
const tokenStorageKey = "jwt-token";

export const AuthContext = createContext<Authstate>({
  isLoggedIn: false,
  isReady: false,
  logIn: async () => {},
  logOut: () => {},
  createUser: async () => {},
  token: "",
  loggedInUser: "",
  loggedInUserId: 0,
  loggedInUserEmail: "",
});

export function AuthProvider({ children }: PropsWithChildren) {
  const [isReady, setIsReady] = useState(false);
  const [isLoggedIn, setIsLoggedIn] = useState(false);
  const [token, setToken] = useState("");
  const [loggedInUser, setLoggedInUser] = useState("");
  const [loggedInUserId, setLoggedInUserId] = useState(0);
  const [loggedInUserEmail, setLoggedInUserEmail] = useState("");

  const storeAuthState = async (newState: {
    isLoggedIn: boolean;
    loggedInUser: string;
    loggedInUserEmail?: string;
    loggedInUserId?: number;
    token?: string;
  }) => {
    try {
      const jsonValue = JSON.stringify(newState);
      await AsyncStorage.setItem(authStorageKey, jsonValue);
      if (newState.token) {
        await AsyncStorage.setItem(tokenStorageKey, newState.token);
      }
    } catch (e) {
      console.error("❌ Error storing auth state", e);
    }
  };

  const logIn = async (
    username: string,
    password: string
  ): Promise<void | string> => {
    console.log("🔐 Login attempt for:", username);

    if (!username || !password) {
      Alert.alert("Error", "Please fill in all fields");
      return "Please fill in all fields";
    }

    try {
      // Hash password
      const hashedPassword = await generateSHA512Hash(password);
      console.log("🔑 Password hashed");

      const loginUrl = `${API_BASE_URL}/auth/login`;
      console.log("📡 Making request to:", loginUrl);

      const res = await fetch(loginUrl, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ username, password: hashedPassword }),
      });

      console.log("📡 Response status:", res.status);

      if (!res.ok) {
        const errorText = await res.text();
        console.log("❌ Error response:", errorText);
        throw new Error("Invalid username or password");
      }

      const data = await res.json();
      console.log("✅ Login successful:", data);

      setIsLoggedIn(true);
      setToken(data.token || "");
      setLoggedInUser(data.username);
      setLoggedInUserId(data.id);
      setLoggedInUserEmail(data.email);

      await storeAuthState({
        isLoggedIn: true,
        loggedInUser: data.username,
        loggedInUserEmail: data.email,
        loggedInUserId: data.id,
        token: data.token,
      });

      router.replace("/");
    } catch (e) {
      console.error("❌ Login error:", e);
      Alert.alert("Login Failed", "Invalid username or password.");
    }
  };

  const logOut = async () => {
    setIsLoggedIn(false);
    setLoggedInUser("");
    setToken("");
    await AsyncStorage.removeItem(tokenStorageKey);
    await storeAuthState({
      isLoggedIn: false,
      loggedInUser: "",
      loggedInUserEmail: "",
    });
    router.replace("/login");
  };

  useEffect(() => {
    const getAuthFromStorage = async () => {
      try {
        const value = await AsyncStorage.getItem(authStorageKey);
        const storedToken = await AsyncStorage.getItem(tokenStorageKey);
        if (value !== null) {
          const auth = JSON.parse(value);
          setIsLoggedIn(auth.isLoggedIn);
          setLoggedInUser(auth.loggedInUser);
          setLoggedInUserEmail(auth.loggedInUserEmail);
          setLoggedInUserId(auth.loggedInUserId);
          setToken(storedToken || auth.token || "");
        }
      } catch (e) {
        console.error("❌ Error getting auth state", e);
      }
      setIsReady(true);
    };
    getAuthFromStorage();
  }, []);

  const createUser = async (
    username: string,
    email: string,
    password: string
  ): Promise<void | string> => {
    console.log("👤 Creating user:", username);

    try {
      username = username.toLowerCase().trim();
      email = email.toLowerCase().trim();
      password = password.trim();

      if (!username || !email || !password) {
        Alert.alert("Error", "Please fill in all fields");
        return "Please fill in all fields";
      }

      const hashedPassword = await generateSHA512Hash(password);
      const registerUrl = `${API_BASE_URL}/users`;
      console.log("📡 Making request to:", registerUrl);

      const response = await fetch(registerUrl, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          username,
          email,
          password: hashedPassword,
        }),
      });

      console.log("📡 Response status:", response.status);

      if (!response.ok) {
        const errorText = await response.text();
        console.log("❌ Error response:", errorText);
        throw new Error("Failed to create user");
      }

      const data = await response.json();
      console.log("✅ User created:", data);
      Alert.alert("Success", "Account created! You can now log in.");
    } catch (error) {
      console.error("❌ Error creating user:", error);
      Alert.alert("Registration Failed", "Could not create account.");
    }
  };

  return (
    <AuthContext.Provider
      value={{
        isLoggedIn,
        createUser,
        logIn,
        logOut,
        token,
        loggedInUser,
        loggedInUserEmail,
        loggedInUserId,
        isReady,
      }}
    >
      {children}
    </AuthContext.Provider>
  );
}
