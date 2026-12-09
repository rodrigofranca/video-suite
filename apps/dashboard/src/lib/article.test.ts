import { describe, expect, it } from 'vitest';
import { articleError, isArticleUrl } from './article';

describe('isArticleUrl', () => {
	it('accepts UOL pages and nothing else', () => {
		expect(isArticleUrl('https://noticias.uol.com.br/cotidiano/x.htm')).toBe(true);
		expect(isArticleUrl(' https://www.uol.com.br/esporte/x.htm ')).toBe(true);
		expect(isArticleUrl('https://evil-uol.com.br/x')).toBe(false);
		expect(isArticleUrl('https://uol.com.br.example.com/x')).toBe(false);
		expect(isArticleUrl('ftp://www.uol.com.br/x')).toBe(false);
		expect(isArticleUrl('www.uol.com.br/x')).toBe(false);
	});
});

describe('articleError', () => {
	it('says what went wrong in Portuguese', () => {
		expect(articleError('url: only pages of uol.com.br can be read')).toBe('Só dá para ouvir matérias do UOL.');
		expect(articleError('url: the page has no article text (only 80 characters): it may be for subscribers')).toMatch(/assinantes/);
		expect(articleError('could not read the page')).toMatch(/Tente de novo/);
		expect(articleError('outra coisa')).toBe('outra coisa');
	});
});
