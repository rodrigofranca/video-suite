/** The voice a text is narrated with (docs/adr/0048). */

export type Gender = 'female' | 'male';

/** The kinds of voice a text may ask for. */
export const GENDERS: { value: Gender; label: string }[] = [
	{ value: 'female', label: 'Feminina' },
	{ value: 'male', label: 'Masculina' }
];

/**
 * The voice services (TTS providers); empty is the server's default
 * (TTS_PROVIDER). A service without its key in .env fails the narration,
 * saying which setting is missing.
 */
export const SERVICES: { value: string; label: string }[] = [
	{ value: '', label: 'Padrão do servidor' },
	{ value: 'edge', label: 'Edge (Microsoft, sem chave; só testes)' },
	{ value: 'google', label: 'Google (Chirp 3 HD)' },
	{ value: 'azure', label: 'Azure (Microsoft)' },
	{ value: 'elevenlabs', label: 'ElevenLabs' },
	{ value: 'gemini', label: 'Gemini (Google)' },
	{ value: 'openai', label: 'OpenAI' }
];

/** What POST /texts takes for the voice; empty fields left out. */
export function voiceFields(gender: Gender | '', provider: string): { gender?: Gender; provider?: string } {
	return { ...(gender ? { gender } : {}), ...(provider ? { provider } : {}) };
}
