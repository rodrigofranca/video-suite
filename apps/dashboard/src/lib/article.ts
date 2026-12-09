/** A UOL article read from its address (docs/adr/0047). */

/** The sites whose articles the API reads (PAGE_HOSTS, by default). */
export const ARTICLE_HOSTS = ['uol.com.br'];

/** Whether an address is a UOL page; the API checks it again. */
export function isArticleUrl(value: string): boolean {
	let u: URL;
	try {
		u = new URL(value.trim());
	} catch {
		return false;
	}
	const host = u.hostname.toLowerCase().replace(/\.$/, '');
	return (u.protocol === 'https:' || u.protocol === 'http:') && ARTICLE_HOSTS.some((h) => host === h || host.endsWith('.' + h));
}

/** The API's message about a page, in Portuguese. */
export function articleError(message: string): string {
	if (/only pages of/.test(message)) return 'Só dá para ouvir matérias do UOL.';
	if (/not a web address|not an address/.test(message)) return 'Isso não parece o endereço de uma página.';
	if (/redirects to another site/.test(message)) return 'A página leva para outro site, que não é do UOL.';
	if (/does not exist/.test(message)) return 'A página não existe. Confira o endereço.';
	if (/no article text|not a web page/.test(message))
		return 'Não achei o texto da matéria nesta página. Ela pode ser só para assinantes, uma galeria ou um vídeo.';
	if (/does not read pages/.test(message)) return 'Esta API não está lendo páginas.';
	if (/could not read the page/.test(message)) return 'Não consegui abrir a página agora. Tente de novo em instantes.';
	return message;
}
