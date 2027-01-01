// Dark text for chips where the user picked the background, whatever the theme.
const ON_CUSTOM_BACKGROUND = { color: '#333' };

export function nameHue(name) {
	let h = 0;
	for (const unit of String(name || '').split('')) {
		h = ((h << 5) - h) + unit.charCodeAt(0);
		h |= 0;
	}
	return ((h % 360) + 360) % 360;
}

/**
 * Vue :style for a tag or context chip. props are the user's own settings for
 * that name (css, bgcolor), if any. By default only the hue is set; the
 * stylesheet mixes it into the theme's surface colour.
 */
export function chipStyle(name, props) {
	const css = props?.css?.trim();
	if (css) return /\bbackground/i.test(css) ? [ON_CUSTOM_BACKGROUND, css] : [{ '--chip-hue': nameHue(name) }, css];
	if (props?.bgcolor) return { backgroundColor: props.bgcolor, ...ON_CUSTOM_BACKGROUND };
	return { '--chip-hue': nameHue(name) };
}
