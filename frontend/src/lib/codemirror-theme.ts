import { EditorView } from '@codemirror/view';
import { HighlightStyle, syntaxHighlighting } from '@codemirror/language';
import { tags as t } from '@lezer/highlight';

export const shadcnThemeBase = EditorView.theme({
	'&': {
		color: 'var(--foreground)',
		backgroundColor: 'var(--background)'
	},
	'.cm-content': {
		caretColor: 'var(--foreground)'
	},
	'.cm-cursor, .cm-dropCursor': { borderLeftColor: 'var(--foreground)' },
	'&.cm-focused .cm-selectionBackground, .cm-selectionBackground, .cm-content ::selection': {
		backgroundColor: 'var(--accent)'
	},
	'.cm-panels': {
		backgroundColor: 'var(--muted)',
		color: 'var(--foreground)'
	},
	'.cm-panels.cm-panels-top': { borderBottom: '2px solid var(--border)' },
	'.cm-panels.cm-panels-bottom': { borderTop: '2px solid var(--border)' },
	'.cm-searchMatch': {
		backgroundColor: 'var(--accent)',
		outline: '1px solid var(--border)'
	},
	'.cm-searchMatch.cm-searchMatch-selected': {
		backgroundColor: 'var(--muted)'
	},
	'.cm-activeLine': { backgroundColor: 'color-mix(in srgb, var(--muted) 50%, transparent)' },
	'.cm-selectionMatch': { backgroundColor: 'var(--accent)' },
	'&.cm-focused .cm-matchingBracket, &.cm-focused .cm-nonmatchingBracket': {
		backgroundColor: 'var(--muted)',
		outline: '1px solid var(--border)'
	},
	'.cm-gutters': {
		backgroundColor: 'var(--background)',
		color: 'var(--muted-foreground)',
		borderRight: '1px solid var(--border)'
	},
	'.cm-activeLineGutter': {
		backgroundColor: 'var(--muted)',
		color: 'var(--foreground)'
	},
	'.cm-tooltip': {
		border: '1px solid var(--border)',
		backgroundColor: 'var(--popover)',
		color: 'var(--popover-foreground)',
		borderRadius: 'var(--radius)'
	},
	'.cm-tooltip.cm-tooltip-autocomplete': {
		'& > ul > li[aria-selected]': {
			backgroundColor: 'var(--accent)',
			color: 'var(--accent-foreground)'
		}
	}
});

const rp = {
	text: 'hsl(245deg, 50%, 91%)',
	love: 'hsl(343deg, 76%, 68%)',
	gold: 'hsl(35deg, 88%, 72%)',
	rose: 'hsl(2deg, 55%, 83%)',
	pine: 'hsl(197deg, 49%, 38%)',
	foam: 'hsl(189deg, 43%, 73%)',
	iris: 'hsl(267deg, 57%, 78%)',
	muted: 'hsl(249deg, 12%, 47%)',
	subtle: 'hsl(248deg, 15%, 61%)'
};

export const shadcnHighlightStyle = HighlightStyle.define([
	{ tag: [t.keyword, t.modifier], color: rp.pine },
	{ tag: [t.name, t.deleted, t.character, t.macroName], color: rp.text },
	{ tag: [t.propertyName], color: rp.iris },
	{ tag: [t.function(t.variableName), t.labelName, t.definition(t.name)], color: rp.rose },
	{
		tag: [t.color, t.constant(t.name), t.standard(t.name), t.typeName, t.className, t.namespace],
		color: rp.foam
	},
	{ tag: [t.operator, t.operatorKeyword, t.punctuation, t.separator], color: rp.subtle },
	{
		tag: [t.url, t.escape, t.regexp, t.link, t.special(t.string), t.string, t.inserted],
		color: rp.gold
	},
	{ tag: [t.meta, t.comment], color: rp.muted, fontStyle: 'italic' },
	{ tag: [t.number, t.bool, t.atom, t.special(t.variableName)], color: rp.love },
	{ tag: t.strong, fontWeight: 'bold' },
	{ tag: t.emphasis, fontStyle: 'italic' },
	{ tag: t.strikethrough, textDecoration: 'line-through' },
	{ tag: t.link, color: rp.iris, textDecoration: 'underline' },
	{ tag: t.heading, fontWeight: 'bold', color: rp.text },
	{ tag: t.invalid, color: rp.love }
]);

export const shadcnTheme = [shadcnThemeBase, syntaxHighlighting(shadcnHighlightStyle)];
