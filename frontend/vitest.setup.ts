if (typeof Element !== 'undefined' && typeof Element.prototype.animate !== 'function') {
	Element.prototype.animate = function animateStub() {
		const animation = {
			onfinish: null as (() => void) | null,
			cancel() {},
			finished: Promise.resolve() as Promise<Animation>
		};
		queueMicrotask(() => animation.onfinish?.());
		return animation as unknown as Animation;
	};
}
