import { z } from 'zod';

// Login validation schema
export const loginSchema = z.object({
    email: z
        .string()
        .min(1, 'Email is required')
        .email('Invalid email address'),
    password: z
        .string()
        .min(1, 'Password is required')
        .min(8, 'Password must be at least 8 characters'),
});

export type LoginFormData = z.infer<typeof loginSchema>;

// Registration validation schema
export const registerSchema = z.object({
    username: z
        .string()
        .min(1, 'Username is required')
        .min(3, 'Username must be at least 3 characters')
        .max(50, 'Username must be less than 50 characters')
        .regex(/^[a-zA-Z0-9_]+$/, 'Username can only contain letters, numbers, and underscores'),

    email: z
        .string()
        .min(1, 'Email is required')
        .email('Invalid email address'),

    phone: z
        .string()
        .optional()
        .refine((val) => !val || /^\d{10,15}$/.test(val.replace(/\D/g, '')), {
            message: 'Invalid phone number format',
        }),

    countryCode: z
        .string()
        .optional(),

    birthMonth: z
        .string()
        .min(1, 'Birth month is required'),

    birthDay: z
        .string()
        .min(1, 'Birth day is required'),

    birthYear: z
        .string()
        .min(1, 'Birth year is required')
        .refine((val) => {
            const year = parseInt(val);
            const currentYear = new Date().getFullYear();
            return year >= currentYear - 120 && year <= currentYear;
        }, {
            message: 'Invalid birth year',
        }),

    password: z
        .string()
        .min(1, 'Password is required')
        .min(8, 'Password must be at least 8 characters')
        .regex(/[A-Z]/, 'Password must contain at least one uppercase letter')
        .regex(/[a-z]/, 'Password must contain at least one lowercase letter')
        .regex(/[0-9]/, 'Password must contain at least one number'),

    confirmPassword: z
        .string()
        .min(1, 'Please confirm your password'),

    acceptedTerms: z
        .boolean()
        .refine((val) => val === true, {
            message: 'You must accept the terms and conditions',
        }),
}).refine((data) => data.password === data.confirmPassword, {
    message: 'Passwords do not match',
    path: ['confirmPassword'],
});

export type RegisterFormData = z.infer<typeof registerSchema>;

// Step-by-step validation schemas for multi-step form
export const registerStep1Schema = z.object({
    username: z
        .string()
        .min(1, 'Username is required')
        .min(3, 'Username must be at least 3 characters')
        .max(50, 'Username must be less than 50 characters')
        .regex(/^[a-zA-Z0-9_]+$/, 'Username can only contain letters, numbers, and underscores'),

    email: z
        .string()
        .optional()
        .refine((val) => !val || z.string().email().safeParse(val).success, {
            message: 'Invalid email address',
        }),

    phone: z
        .string()
        .optional()
        .refine((val) => !val || /^\d{10,15}$/.test(val.replace(/\D/g, '')), {
            message: 'Invalid phone number format',
        }),

    birthMonth: z
        .string()
        .min(1, 'Birth month is required'),

    birthDay: z
        .string()
        .min(1, 'Birth day is required'),

    birthYear: z
        .string()
        .min(1, 'Birth year is required'),
}).refine((data) => {
    // Either email or phone must be provided
    return data.email || data.phone;
}, {
    message: 'Either email or phone number is required',
});

export const registerStep2Schema = z.object({
    email: z
        .string()
        .min(1, 'Email is required')
        .email('Invalid email address'),

    password: z
        .string()
        .min(1, 'Password is required')
        .min(8, 'Password must be at least 8 characters')
        .regex(/[A-Z]/, 'Password must contain at least one uppercase letter')
        .regex(/[a-z]/, 'Password must contain at least one lowercase letter')
        .regex(/[0-9]/, 'Password must contain at least one number'),

    confirmPassword: z
        .string()
        .min(1, 'Please confirm your password'),
}).refine((data) => data.password === data.confirmPassword, {
    message: 'Passwords do not match',
    path: ['confirmPassword'],
});

export const registerStep3Schema = z.object({
    acceptedTerms: z
        .boolean()
        .refine((val) => val === true, {
            message: 'You must accept the terms and conditions',
        }),
});

