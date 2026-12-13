import { describe, expect, it } from 'vitest';
import { GENDERS, SERVICES, voiceFields } from './voices';

describe('voices', () => {
	it('offers a female and a male voice and every service, the default first', () => {
		expect(GENDERS.map((g) => g.value)).toEqual(['female', 'male']);
		expect(SERVICES[0].value).toBe('');
		expect(SERVICES.map((s) => s.value)).toContain('elevenlabs');
	});

	it('sends only what was chosen', () => {
		expect(voiceFields('', '')).toEqual({});
		expect(voiceFields('male', 'elevenlabs')).toEqual({ gender: 'male', provider: 'elevenlabs' });
	});
});
