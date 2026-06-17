/* Excluded from this release type: A11yAnnouncer */

/**
 * Handle for a cancellable async operation.
 */
export declare interface AbortableOperation<T> {
    /** The promise for the operation. */
    promise: Promise<T>;
    /** Aborts the operation. */
    abort: () => void;
    /** The AbortSignal being used. */
    signal: AbortSignal;
}

/* Excluded from this release type: ActionArg */

/**
 * Fluent builder for ActionDescriptor
 *
 * Implements ActionDescriptor interface so it can be used directly without calling build().
 */
export declare class ActionBuilder<T = unknown> implements ActionDescriptor<T> {
    private readonly _action;
    private readonly _args;
    private _method?;
    private _optimistic?;
    private _onSuccess?;
    private _onError?;
    private _onComplete?;
    private _loading?;
    private _debounce?;
    private _retry?;
    private _timeout?;
    private _signal?;
    private _suppressHelpers;
    constructor(actionName: string, args: unknown[]);
    get action(): string;
    get args(): unknown[];
    get method(): ActionMethod | undefined;
    get optimistic(): (() => void) | undefined;
    get onSuccess(): ((response: T) => void | ActionDescriptor) | undefined;
    get onError(): ((error: ActionError) => void) | undefined;
    get onComplete(): (() => void) | undefined;
    get loading(): string | HTMLElement | boolean | undefined;
    get debounce(): number | undefined;
    get retry(): RetryConfig | undefined;
    get timeout(): number | undefined;
    get signal(): AbortSignal | undefined;
    get shouldSuppressHelpers(): boolean;
    /**
     * Set HTTP method
     */
    setMethod(method: ActionMethod): this;
    /**
     * Set optimistic update callback
     *
     * Runs immediately before the server request.
     */
    setOptimistic(fn: () => void): this;
    /**
     * Set success callback
     *
     * Can return another ActionDescriptor to chain actions.
     */
    setOnSuccess(fn: (response: T) => void | ActionDescriptor): this;
    /**
     * Set error callback
     *
     * Use this to rollback optimistic updates.
     */
    setOnError(fn: (error: ActionError) => void): this;
    /**
     * Set complete callback
     *
     * Runs after success or error, always.
     */
    setOnComplete(fn: () => void): this;
    /**
     * Set loading state target
     *
     * - `true`: Apply to trigger element
     * - `string`: CSS selector
     * - `HTMLElement`: Specific element
     */
    setLoading(target: string | HTMLElement | boolean): this;
    /**
     * Set debounce delay (Phase 2)
     */
    setDebounce(ms: number): this;
    /**
     * Set retry configuration
     */
    setRetry(attempts: number, backoff?: RetryBackoff): this;
    /**
     * Set timeout in milliseconds
     *
     * Request will be aborted after this duration.
     */
    setTimeout(ms: number): this;
    /**
     * Set external abort signal for cancellation
     *
     * Allows external cancellation of the request.
     */
    setSignal(signal: AbortSignal): this;
    /**
     * Alias for setMethod()
     * @see setMethod
     */
    withMethod(method: ActionMethod): this;
    /**
     * Alias for setOptimistic() - matches doc2.md API
     * @see setOptimistic
     *
     * @example
     * ```typescript
     * action('likePost', postId)
     *     .optimistic(() => refs.icon.textContent = '❤️')
     * ```
     */
    withOptimistic(fn: () => void): this;
    /**
     * Alias for setOnSuccess() - matches doc2.md API
     * @see setOnSuccess
     */
    withOnSuccess(fn: (response: T) => void | ActionDescriptor): this;
    /**
     * Alias for setOnError() - matches doc2.md API
     * @see setOnError
     */
    withOnError(fn: (error: ActionError) => void): this;
    /**
     * Alias for setOnComplete()
     * @see setOnComplete
     */
    withOnComplete(fn: () => void): this;
    /**
     * Alias for setLoading() - matches doc2.md API
     * @see setLoading
     *
     * @example
     * ```typescript
     * action('saveForm')
     *     .loading(true)
     *     .loading('#submit-btn')
     * ```
     */
    withLoading(target: string | HTMLElement | boolean): this;
    /**
     * Alias for setDebounce() - matches doc2.md API
     * @see setDebounce
     */
    withDebounce(ms: number): this;
    /**
     * Alias for setRetry() - matches doc2.md API
     * @see setRetry
     *
     * @example
     * ```typescript
     * action('saveDocument')
     *     .retry(3, 'exponential')
     * ```
     */
    withRetry(attempts: number, backoff?: RetryBackoff): this;
    /**
     * Alias for setTimeout()
     * @see setTimeout
     *
     * @example
     * ```typescript
     * action('uploadFile', file)
     *     .timeout(30000)  // 30 second timeout
     * ```
     */
    withTimeout(ms: number): this;
    /**
     * Alias for setSignal()
     * @see setSignal
     *
     * @example
     * ```typescript
     * const controller = new AbortController();
     * action('longRunningTask')
     *     .signal(controller.signal);
     *
     * // Later, to cancel:
     * controller.abort();
     * ```
     */
    withSignal(signal: AbortSignal): this;
    /**
     * Suppress automatic execution of server-response helpers.
     *
     * When called, helpers returned by the server (e.g. redirect, resetForm)
     * will NOT be executed automatically. This is useful when you need to
     * process the response programmatically and don't want side effects.
     *
     * The helpers are still available on the DirectCallResponse for manual
     * inspection when using `.call()`.
     *
     * @example
     * ```typescript
     * const result = await action.media.uploadRequest(payload)
     *     .suppressHelpers()
     *     .call();
     * // Server-side redirect helper is NOT auto-executed
     * ```
     */
    suppressHelpers(): this;
    /**
     * Build the final ActionDescriptor
     *
     * Note: The builder itself implements ActionDescriptor, so calling build()
     * is optional. You can use the builder directly.
     */
    build(): ActionDescriptor<T>;
    /**
     * Execute the action directly and return the typed response.
     *
     * This is an imperative alternative to the callback pattern, useful in
     * component scripts where you need the response data directly.
     *
     * Helpers from the server response are processed automatically before
     * the promise resolves.
     *
     * @returns Promise resolving to the typed response data
     *
     * @example
     * ```typescript
     * // In a pkc component script
     * const result = await action.media.search({query: 'test'}).call();
     * // result is typed as SearchResponse
     *
     * // With error handling
     * try {
     *     const data = await action.media.fileMove(payload).call();
     * } catch (error) {
     *     // error is ActionError with status, message, validationErrors
     * }
     * ```
     */
    call(): Promise<T>;
}

/* Excluded from this release type: ActionCompletePayload */

/**
 * Describes a server action with lifecycle callbacks
 */
declare interface ActionDescriptor<T = unknown> {
    /** Server action name to call */
    action: string;
    /** Arguments to pass to the action */
    args?: unknown[];
    /** HTTP method (default: POST) */
    method?: ActionMethod;
    /** Run immediately before server call */
    optimistic?: () => void;
    /** Run after successful response; can return another action to chain */
    onSuccess?: (response: T) => void | ActionDescriptor;
    /** Run if server returns error */
    onError?: (error: ActionError) => void;
    /** Run always (success or error) */
    onComplete?: () => void;
    /** Loading state target: true = element, string = selector, HTMLElement = specific element */
    loading?: string | HTMLElement | boolean;
    /** Debounce ms before sending */
    debounce?: number;
    /** Retry configuration */
    retry?: RetryConfig;
    /** Timeout in milliseconds - request will be aborted after this duration */
    timeout?: number;
    /** External AbortSignal for request cancellation */
    signal?: AbortSignal;
    /** Whether to suppress automatic helper execution from server response */
    shouldSuppressHelpers?: boolean;
}

/**
 * Error returned when an action fails
 */
declare interface ActionError {
    /** HTTP status code (0 for network errors) */
    status: number;
    /** Error message */
    message: string;
    /** Field-level validation errors */
    validationErrors?: Record<string, string[]>;
    /** Raw response data */
    data?: unknown;
}

/**
 * PK Action - Action Descriptor Pattern for Optimistic UI
 *
 * Provides a fluent API for defining server actions with optimistic updates,
 * error handling, and loading states.
 *
 * @example
 * ```typescript
 * // Simple action
 * export function likePost(postId: number) {
 *     return action('likePost', postId)
 *         .optimistic(() => {
 *             refs.likeIcon.textContent = '❤️';
 *             refs.likeCount.textContent = String(Number(refs.likeCount.textContent) + 1);
 *         })
 *         .onError(() => {
 *             refs.likeIcon.textContent = '🤍';
 *             refs.likeCount.textContent = String(Number(refs.likeCount.textContent) - 1);
 *         })
 *         .loading(true);
 *
 * // Direct call (imperative style)
 * const response = await action.media.search({query: 'test'}).call();
 * // response is typed as SearchResponse
 * }
 *
 * // With type-safe response
 * export function createOrder(data: OrderData) {
 *     return action<Order>('createOrder', data)
 *         .onSuccess((order) => navigate(`/orders/${order.id}`))
 *         .onError((err) => showFieldErrors(err.validationErrors));
 * }
 * ```
 */
/**
 * HTTP methods supported by action descriptors
 */
declare type ActionMethod = 'GET' | 'POST' | 'PUT' | 'PATCH' | 'DELETE';

/* Excluded from this release type: ActionPayload */

/* Excluded from this release type: addFragmentQuery */

/* Excluded from this release type: AnnouncementPriority */

/* Excluded from this release type: autoRefresh */

/**
 * Sets up automatic refresh for a partial at a specified interval
 *
 * @returns Cleanup function to stop the auto-refresh
 *
 * @example
 * ```typescript
 * // Simple auto-refresh every 5 seconds
 * const stop = autoRefresh('live-orders', { interval: 5000 });
 *
 * // With visibility check (only refresh when tab is visible)
 * const stop = autoRefresh('live-metrics', {
 *     interval: 5000,
 *     when: () => document.visibilityState === 'visible'
 * });
 *
 * // Stop refreshing
 * stop();
 * ```
 */
declare function autoRefresh_2(name: string, options: AutoRefreshOptions): () => void;

/**
 * Configuration options for autoRefresh().
 */
export declare interface AutoRefreshOptions {
    /** Interval between refreshes in milliseconds. */
    interval: number;
    /** Condition function - skip refresh if returns false. */
    when?: () => boolean;
    /** Error handling: 'retry' (default) or 'stop'. */
    onError?: 'retry' | 'stop';
    /** Maximum retry attempts before stopping (default: 3). */
    maxRetries?: number;
}

/* Excluded from this release type: BrowserAPIs */

/* Excluded from this release type: browserAPIs */

/* Excluded from this release type: browserDOMOperations */

/* Excluded from this release type: browserHTTPOperations */

/* Excluded from this release type: browserWindowOperations */

/* Excluded from this release type: buildRemoteUrl */

/* Excluded from this release type: buildUrl */

/**
 * Builds a URL with query parameters
 *
 * @param path - Base path
 * @param params - Query parameters to add
 * @param hash - Optional hash fragment
 * @returns Constructed URL string
 *
 * @example
 * ```typescript
 * const url = buildUrl('/products', { category: 'electronics', page: '2' });
 * // '/products?category=electronics&page=2'
 *
 * const urlWithHash = buildUrl('/docs', { version: '2.0' }, 'installation');
 * // '/docs?version=2.0#installation'
 * ```
 */
declare function buildUrl_2(path: string, params?: Record<string, string | number | boolean | null | undefined>, hash?: string): string;

/* Excluded from this release type: bus */

/**
 * Executes an action directly and returns the typed response.
 *
 * This is used by ActionBuilder.call() for imperative action execution.
 * Helpers are processed automatically before returning.
 *
 * @param actionName - The action name (e.g., 'media.Search')
 * @param args - Arguments to pass to the action
 * @param method - HTTP method (default: POST)
 * @param options - Optional timeout and abort signal
 * @returns The action response with typed data
 */
export declare function callServerActionDirect<T = unknown>(actionName: string, args: unknown[], method?: string, options?: DirectCallOptions): Promise<DirectCallResponse<T>>;

/**
 * Node in a cascade reload tree.
 */
export declare interface CascadeNode {
    /** Partial name. */
    name: string;
    /** Child partials to reload after this one. */
    children?: CascadeNode[];
}

/**
 * Configuration options for reloadCascade().
 */
export declare interface CascadeOptions {
    /** Arguments to pass to all partials. */
    args?: Record<string, unknown>;
    /** Called when a node completes. */
    onNodeComplete?: (name: string) => void;
}

/**
 * PK Lifecycle - Full lifecycle hooks with MutationObserver
 *
 * Provides PKC-compatible lifecycle hooks for PK partials:
 * - onConnected: Called when partial is mounted to DOM
 * - onDisconnected: Called when partial is removed from DOM
 * - onBeforeRender: Called before partial reload
 * - onAfterRender: Called after partial reload
 * - onUpdated: Called after partial content is updated
 */
declare type CleanupFn = () => void;

/**
 * Clears all debounce timers (mainly for testing)
 */
export declare function clearAllDebounceTimers(): void;

/**
 * Clears the global error handler (mainly for testing)
 */
export declare function clearGlobalErrorHandler(): void;

/* Excluded from this release type: createA11yAnnouncer */

/* Excluded from this release type: createActionBuilder */

/* Excluded from this release type: createBrowserAPIs */

/* Excluded from this release type: createDOMBinder */

/* Excluded from this release type: createErrorDisplay */

/* Excluded from this release type: createEventBus */

/* Excluded from this release type: createFetchClient */

/* Excluded from this release type: createFormStateManager */

/* Excluded from this release type: createHelperRegistry */

/* Excluded from this release type: createHookManager */

/* Excluded from this release type: createLinkHeaderParser */

/* Excluded from this release type: createLoaderUI */

/* Excluded from this release type: createModalManager */

/* Excluded from this release type: createModuleLoader */

/* Excluded from this release type: createNetworkStatus */

/* Excluded from this release type: createPageContext */

/* Excluded from this release type: createRefs */

/**
 * PK Refs - Scoped element access via p-ref attributes
 */
/**
 * Creates a proxy-based refs object that lazily queries elements by p-ref attribute.
 *
 * When the scope element has a `partial` attribute, refs are searched across ALL
 * elements with that same partial ID. This handles the case where partial content
 * is distributed across multiple slots of a parent component - each slot container
 * becomes a sibling with the same partial ID, and refs need to be accessible
 * across all of them.
 *
 * @param scope - The element to scope queries to (defaults to document.body)
 * @returns A proxy that returns elements by their p-ref name
 */
declare function createRefs_2(scope?: Element): Record<string, HTMLElement | null>;

/* Excluded from this release type: createRemoteRenderer */

/* Excluded from this release type: createRouter */

/* Excluded from this release type: createSpriteSheetManager */

/* Excluded from this release type: createSSESubscription */

/**
 * Creates an SSE subscription with more detailed state tracking.
 *
 * Use this when you need to monitor connection state or access reconnect count.
 *
 * @param name - Partial name to reload on message.
 * @param options - SSE configuration options.
 * @returns An SSESubscription with state tracking.
 *
 * @example
 * ```typescript
 * const subscription = createSSESubscription('live-data', {
 *     url: '/api/events/data',
 *     onOpen: () => console.log('Connected'),
 *     onClose: () => console.log('Disconnected')
 * });
 *
 * // Check state
 * console.log(subscription.state); // 'connecting', 'open', 'closed', or 'error'
 * console.log(subscription.reconnectCount);
 *
 * // Stop
 * subscription.unsubscribe();
 * ```
 */
declare function createSSESubscription_2(name: string, options: SSEOptions): SSESubscription;

/* Excluded from this release type: createSyncPartialManager */

/* Excluded from this release type: currentRoute */

/**
 * Gets information about the current route
 *
 * @returns RouteInfo object with path, query, hash, and helper methods
 *
 * @example
 * ```typescript
 * const route = currentRoute();
 *
 * // Basic info
 * console.log(route.path);   // '/products/electronics'
 * console.log(route.query);  // { page: '2', sort: 'price' }
 * console.log(route.hash);   // 'reviews'
 * console.log(route.href);   // 'https://example.com/products/electronics?page=2#reviews'
 *
 * // Helper methods
 * const page = route.getParam('page');  // '2'
 * const hasSort = route.hasParam('sort');  // true
 * const tags = route.getParams('tag');  // ['a', 'b'] for ?tag=a&tag=b
 * ```
 */
declare function currentRoute_2(): RouteInfo;

/* Excluded from this release type: debounce */

/**
 * PK Utilities - debounce, throttle
 */
/**
 * Creates a debounced version of a function that delays execution
 * until after the specified milliseconds have elapsed since the last call.
 *
 * @param fn - Function to debounce
 * @param ms - Delay in milliseconds
 * @returns Debounced function
 *
 * @example
 * ```ts
 * refs.search.addEventListener('input', debounce(() => {
 *   partial('results').reload({ q: refs.search.value });
 * }, 300));
 * ```
 */
declare function debounce_2<T extends (...args: unknown[]) => unknown>(fn: T, ms: number): (...args: Parameters<T>) => void;

/* Excluded from this release type: debounceAsync */

/**
 * Creates a debounced version of a function
 *
 * The function will only execute after the specified delay has passed
 * without any new calls.
 *
 * @param fn - Function to debounce
 * @param delay - Delay in milliseconds
 * @returns Debounced function with cancel method
 *
 * @example
 * ```typescript
 * const debouncedSearch = debounceAsync(async (query: string) => {
 *     return await searchAPI(query);
 * }, 300);
 *
 * // Only the last call within 300ms will execute
 * debouncedSearch('h');
 * debouncedSearch('he');
 * debouncedSearch('hello'); // Only this executes
 *
 * // Cancel pending execution
 * debouncedSearch.cancel();
 * ```
 */
declare function debounceAsync_2<T extends unknown[], R>(fn: (...args: T) => Promise<R>, delay: number): ((...args: T) => Promise<R>) & {
    cancel: () => void;
};

/* Excluded from this release type: deferred */

/**
 * Creates a deferred promise that can be resolved/rejected externally
 *
 * @returns Object with promise, resolve, and reject
 *
 * @example
 * ```typescript
 * const { promise, resolve, reject } = deferred<string>();
 *
 * // Pass promise to something that will await it
 * someAsyncConsumer(promise);
 *
 * // Resolve it later
 * setTimeout(() => resolve('done'), 1000);
 * ```
 */
declare function deferred_2<T>(): {
    promise: Promise<T>;
    resolve: (value: T) => void;
    reject: (reason?: unknown) => void;
};

/**
 * Holds options for direct action calls.
 */
export declare interface DirectCallOptions {
    /** Request timeout in milliseconds. */
    timeout?: number;
    /** AbortSignal for external cancellation. */
    signal?: AbortSignal;
    /** When true, server-response helpers are not auto-executed. */
    suppressHelpers?: boolean;
}

/**
 * Holds the response from a direct action call.
 */
export declare interface DirectCallResponse<T = unknown> {
    /** The typed response data from the action. */
    data: T;
    /** HTTP status code from the server. */
    status: number;
    /** Optional message from the server. */
    message?: string;
    /** Helper calls from the server response (available when suppressHelpers is used). */
    helpers?: HelperCall[];
}

/* Excluded from this release type: dispatch */

/**
 * Dispatches a custom event to a target element
 *
 * Supports targeting by:
 * - p-ref name (e.g., 'cart-icon')
 * - CSS selector (e.g., '#myElement', '.my-class')
 * - HTMLElement reference
 *
 * @param target - Target specification (p-ref name, selector, or element)
 * @param eventName - Event name (e.g., 'item:added', 'cart:updated')
 * @param detail - Event detail payload
 * @param options - Event options (bubbles, composed)
 *
 * @example
 * ```typescript
 * // Dispatch to element by p-ref
 * dispatch('cart-icon', 'item:added', { count: 5 });
 *
 * // Dispatch to element by selector
 * dispatch('#my-component', 'update', { value: 42 });
 *
 * // Dispatch with custom options
 * dispatch('modal', 'close', null, { bubbles: false });
 * ```
 */
declare function dispatch_2(target: string | HTMLElement, eventName: string, detail?: unknown, options?: DispatchOptions): void;

/**
 * PK Events - Dispatch and listen helpers for PK/PKC communication
 *
 * Provides utilities for cross-component event communication using
 * CustomEvents with automatic element resolution.
 *
 * @example
 * ```typescript
 * // Dispatch event to a PKC by ref
 * dispatch('cart-icon', 'item:added', { productId: 123, quantity: 1 });
 *
 * // Listen for events from a PKC
 * const unsub = listen('cart-button', 'cart:updated', (event) => {
 *     console.log('Cart updated:', event.detail);
 *     reloadPartial('cart-summary');
 * });
 *
 * // Listen for any event on document
 * const unsub = listen('*', 'user:login', (event) => {
 *     console.log('User logged in');
 * });
 *
 * // Cleanup
 * onCleanup(unsub);
 * ```
 */
export declare interface DispatchOptions {
    /** Whether the event bubbles up through the DOM (default: true) */
    bubbles?: boolean;
    /** Whether the event can cross shadow DOM boundary (default: true) */
    composed?: boolean;
}

/* Excluded from this release type: dom */

/* Excluded from this release type: DomAPI */

/* Excluded from this release type: DOMBinder */

/* Excluded from this release type: DOMBinderCallbacks */

/* Excluded from this release type: DOMOperations */

/* Excluded from this release type: ErrorDisplay */

/* Excluded from this release type: ErrorDisplayOptions */

/* Excluded from this release type: ErrorPayload */

/* Excluded from this release type: EventBus */

/* Excluded from this release type: EventCallback */

/* Excluded from this release type: extractParams */

/**
 * Extracts path parameters from the current URL based on a pattern
 *
 * @param pattern - Path pattern with :param placeholders
 * @returns Object with extracted parameters, or null if pattern doesn't match
 *
 * @example
 * ```typescript
 * // Current path: '/products/electronics/laptop-123'
 * const params = extractParams('/products/:category/:id');
 * // { category: 'electronics', id: 'laptop-123' }
 *
 * // Pattern doesn't match
 * const params = extractParams('/users/:id');
 * // null
 * ```
 */
declare function extractParams_2(pattern: string): Record<string, string> | null;

/* Excluded from this release type: FetchClient */

/* Excluded from this release type: FetchClientDependencies */

/* Excluded from this release type: FetchClientOptions */

/* Excluded from this release type: FetchResult */

/* Excluded from this release type: findClosestMatch */

/* Excluded from this release type: formData */

/**
 * Creates a FormDataHandle for easy form data access
 *
 * @param selector - Form selector or HTMLFormElement
 * @returns FormDataHandle for accessing form data
 *
 * @example
 * ```typescript
 * const data = formData('#checkout-form');
 *
 * // Get as object
 * const obj = data.toObject();
 * // { name: 'John', email: 'john@example.com', items: ['a', 'b'] }
 *
 * // Get specific field
 * const email = data.get('email');
 *
 * // Send as JSON
 * fetch('/api/checkout', {
 *     method: 'POST',
 *     headers: { 'Content-Type': 'application/json' },
 *     body: data.toJSON()
 * });
 *
 * // Send as FormData
 * fetch('/api/upload', {
 *     method: 'POST',
 *     body: data.toFormData()
 * });
 * ```
 */
declare function formData_2(selector: string | HTMLFormElement): FormDataHandle;

/**
 * PK Form - Form handling utilities for PK files
 *
 * Provides easy form data access and client-side validation.
 *
 * @example
 * ```typescript
 * // Get form data
 * const data = formData('#my-form');
 * console.log(data.toObject()); // { name: 'John', email: 'john@example.com' }
 *
 * // Validate form
 * const result = validate('#my-form', {
 *     name: { required: true, minLength: 2 },
 *     email: { required: true, format: 'email' }
 * });
 *
 * if (!result.isValid) {
 *     result.focus(); // Focus first invalid field
 *     console.log(result.errors); // { email: ['Invalid email format'] }
 * }
 * ```
 */
export declare interface FormDataHandle {
    /** Convert form data to a plain object */
    toObject(): Record<string, unknown>;
    /** Get the native FormData object */
    toFormData(): FormData;
    /** Convert form data to JSON string */
    toJSON(): string;
    /** Get a specific field value */
    get(key: string): unknown;
    /** Check if a field exists */
    has(key: string): boolean;
    /** Get all values for a field (useful for multi-select/checkboxes) */
    getAll(key: string): unknown[];
}

declare type FormDataObject = Record<string, FormDataValue | FormDataValue[]>;

declare type FormDataValue = string | number | boolean;

/* Excluded from this release type: FormStateManager */

/* Excluded from this release type: FormStateManagerDependencies */

/* Excluded from this release type: FormStatePayload */

/* Excluded from this release type: fragmentMorpher */

/* Excluded from this release type: FrameworkReadyPayload */

/* Excluded from this release type: getActiveRefresherCount */

/**
 * Gets the count of active auto-refreshers
 *
 * Useful for debugging or testing.
 */
declare function getActiveRefresherCount_2(): number;

/* Excluded from this release type: getGlobalPageContext */

/** Global error handler function type */
export declare type GlobalActionErrorHandler = (error: ActionError, descriptor: ActionDescriptor) => void;

/* Excluded from this release type: go */

/**
 * Navigates to a specific point in history
 *
 * @param delta - Number of steps (negative for back, positive for forward)
 *
 * @example
 * ```typescript
 * go(-2); // Go back 2 pages
 * go(1);  // Go forward 1 page
 * ```
 */
declare function go_2(delta: number): void;

/* Excluded from this release type: goBack */

/**
 * Navigates back in history
 *
 * @example
 * ```typescript
 * goBack();
 * ```
 */
declare function goBack_2(): void;

/* Excluded from this release type: goForward */

/**
 * Navigates forward in history
 *
 * @example
 * ```typescript
 * goForward();
 * ```
 */
declare function goForward_2(): void;

/**
 * Handles an action descriptor through its full lifecycle
 *
 * 1. Applies debounce if configured
 * 2. Runs optimistic update immediately
 * 3. Shows loading state
 * 4. Calls server action (with retry if configured)
 * 5. On success: calls onSuccess, chains if it returns another action
 * 6. On error: calls global handler, then onError for rollback
 * 7. Always: calls onComplete, hides loading
 *
 * @param descriptor - The action descriptor to execute
 * @param element - The triggering element (for loading state)
 * @param event - The original event (optional)
 */
export declare function handleAction(descriptor: ActionDescriptor, element: HTMLElement, event?: Event): Promise<void>;

/**
 * Holds data for a helper call from server response.
 */
declare interface HelperCall {
    /** The name of the helper to execute. */
    name: string;
    /** Optional arguments to pass to the helper. */
    args?: unknown[];
}

/* Excluded from this release type: HelperRegistry */

/* Excluded from this release type: HookCallback */

/* Excluded from this release type: HookEvent */

/* Excluded from this release type: HookEventType */

/* Excluded from this release type: HookManager */

/* Excluded from this release type: HookOptions */

/* Excluded from this release type: HookPayloads */

/* Excluded from this release type: HooksAPI */

/* Excluded from this release type: HTTPOperations */

/* Excluded from this release type: initAutoRefreshObserver */

/**
 * PK Auto-Refresh Observer
 *
 * Watches for elements with data-auto-refresh attribute and manages their refresh cycles.
 * Declarative alternative to calling autoRefresh() programmatically.
 *
 * @example
 * ```html
 * <!-- Auto-refresh every 5 seconds -->
 * <div data-partial="live-orders" data-auto-refresh="5000">
 *   <!-- Server-rendered content -->
 * </div>
 *
 * <!-- Auto-refresh with custom settings via data attributes -->
 * <div data-partial="metrics"
 *      data-auto-refresh="3000"
 *      data-auto-refresh-when="visible">
 *   <!-- Only refreshes when tab is visible -->
 * </div>
 * ```
 */
/**
 * Initialises the auto-refresh observer
 *
 * Call this once during application initialisation.
 * It will automatically manage data-auto-refresh elements.
 */
declare function initAutoRefreshObserver_2(): void;

/* Excluded from this release type: _initCleanupObserver */

/* Excluded from this release type: initModuleLoaderFromPage */

/* Excluded from this release type: isSameDomain */

/* Excluded from this release type: LinkHeaderParser */

/* Excluded from this release type: listen */

/**
 * Listens for custom events on a target element
 *
 * Supports targeting by:
 * - '*' for document-wide listening
 * - p-ref name (e.g., 'cart-icon')
 * - CSS selector (e.g., '#myElement', '.my-class')
 * - HTMLElement reference
 *
 * @param target - Target specification ('*' for document, p-ref name, selector, or element)
 * @param eventName - Event name to listen for
 * @param callback - Event handler function
 * @returns Unsubscribe function to remove the listener
 *
 * @example
 * ```typescript
 * // Listen on specific element
 * const unsub = listen('cart-button', 'product:added', (e) => {
 *     console.log('Product added:', e.detail.productId);
 * });
 *
 * // Listen on document (catches all bubbling events)
 * const unsub = listen('*', 'user:logout', () => {
 *     window.location.href = '/login';
 * });
 *
 * // Cleanup when element is removed
 * onCleanup(unsub);
 * ```
 */
declare function listen_2(target: string | HTMLElement | '*', eventName: string, callback: PKEventListener): () => void;

/* Excluded from this release type: listenOnce */

/**
 * Listens for an event once, then automatically unsubscribes
 *
 * @param target - Target specification
 * @param eventName - Event name to listen for
 * @param callback - Event handler function
 * @returns Unsubscribe function (useful if you want to cancel before event fires)
 *
 * @example
 * ```typescript
 * // Wait for a single event
 * listenOnce('modal', 'closed', () => {
 *     console.log('Modal was closed');
 * });
 * ```
 */
declare function listenOnce_2(target: string | HTMLElement | '*', eventName: string, callback: PKEventListener): () => void;

/* Excluded from this release type: LoaderUI */

/* Excluded from this release type: LoaderUIOptions */

/* Excluded from this release type: loading */

/**
 * Wraps a promise with visual loading state
 *
 * Applies a CSS class and optionally disables the element while the promise is pending.
 *
 * @param target - CSS selector or element to apply loading state to
 * @param promise - Promise to await
 * @param options - Loading state options
 * @returns The resolved promise value
 *
 * @example
 * ```typescript
 * // Basic usage - adds 'loading' class during operation
 * const result = await loading('#save-btn', saveData());
 *
 * // With text replacement
 * const result = await loading('#submit', submitForm(), {
 *     text: 'Submitting...',
 *     disabled: true
 * });
 *
 * // With minimum duration to prevent flicker
 * const result = await loading('.fetch-btn', fetchList(), {
 *     minDuration: 300
 * });
 *
 * // With callbacks
 * const result = await loading('#action', performAction(), {
 *     onStart: () => console.log('Started'),
 *     onEnd: () => console.log('Finished')
 * });
 * ```
 */
declare function loading_2<T>(target: string | HTMLElement, promise: Promise<T>, options?: LoadingOptions): Promise<T>;

/**
 * PK UI - UI state management utilities for PK files
 *
 * Provides helpers for managing loading states and retry logic.
 *
 * @example
 * ```typescript
 * // Show loading state while fetching
 * const result = await loading('#submit-btn', fetchData(), {
 *     text: 'Submitting...',
 *     disabled: true
 * });
 *
 * // Retry failed operations with exponential backoff
 * const data = await withRetry(() => fetch('/api/data'), {
 *     attempts: 3,
 *     backoff: 'exponential'
 * });
 * ```
 */
/**
 * Configuration options for the loading() function.
 */
export declare interface LoadingOptions {
    /** CSS class to add during loading (default: 'loading'). */
    className?: string;
    /** Text to show during loading (replaces innerText). */
    text?: string;
    /** Disable the element during loading (default: true). */
    disabled?: boolean;
    /** Minimum duration in ms to show loading state (prevents flicker). */
    minDuration?: number;
    /** Called when loading starts. */
    onStart?: () => void;
    /** Called when loading ends (success or error). */
    onEnd?: () => void;
}

/**
 * Makes an object reactive by wrapping it in a Proxy.
 * Changes to properties trigger scheduleRender and track changed props.
 *
 * @param obj - The object to make reactive.
 * @param context - Optional reactive context for render scheduling.
 * @param parentProp - Optional parent property name for tracking nested changes.
 * @returns A reactive proxy wrapping the object.
 */
export declare function makeReactive<T extends object>(obj: T, context?: ReactiveContext, parentProp?: string): T;

/* Excluded from this release type: matchPath */

/**
 * Checks if the current path matches a pattern
 *
 * @param pattern - Path pattern (supports * wildcard and :param placeholders)
 * @returns True if current path matches
 *
 * @example
 * ```typescript
 * // Exact match
 * matchPath('/products'); // true if path is '/products'
 *
 * // Wildcard
 * matchPath('/products/*'); // true for '/products/123', '/products/abc', etc.
 *
 * // Parameter placeholder
 * matchPath('/products/:id'); // true for '/products/123'
 * ```
 */
declare function matchPath_2(pattern: string): boolean;

/* Excluded from this release type: ModalManager */

/* Excluded from this release type: ModalManagerDependencies */

/* Excluded from this release type: ModalPayload */

/* Excluded from this release type: ModalRequestOptions */

/* Excluded from this release type: ModuleLoader */

/* Excluded from this release type: MorphOptions */

/**
 * Configuration options for watchMutations().
 */
export declare interface MutationWatchOptions {
    /** Watch for child additions/removals (default: true). */
    childList?: boolean;
    /** Watch attribute changes (default: false). */
    attributes?: boolean;
    /** Watch text content changes (default: false). */
    characterData?: boolean;
    /** Watch all descendants, not just direct children (default: false). */
    subtree?: boolean;
    /** Only watch specific attributes. */
    attributeFilter?: string[];
}

/* Excluded from this release type: navigate */

/**
 * Navigates to a URL using the framework or History API
 *
 * @param url - URL to navigate to
 * @param options - Navigation options
 *
 * @example
 * ```typescript
 * // Basic navigation
 * await navigate('/products');
 *
 * // Replace history entry (back button skips this page)
 * await navigate('/login', { replace: true });
 *
 * // Navigate without scrolling to top
 * await navigate('/products?page=2', { scroll: false });
 *
 * // Pass state to the new page
 * await navigate('/checkout', { state: { fromCart: true } });
 *
 * // Force full page reload
 * await navigate('/external-page', { fullReload: true });
 * ```
 */
declare function navigate_2(url: string, options?: PKNavigateOptions): Promise<void>;

/* Excluded from this release type: NavigateOptions */

/* Excluded from this release type: NavigationCompletePayload */

/* Excluded from this release type: NavigationErrorPayload */

export declare interface NavigationGuard {
    /** Called before navigation. Return false to cancel. */
    beforeNavigate?: (to: string, from: string) => boolean | Promise<boolean>;
    /** Called after navigation completes */
    afterNavigate?: (to: string, from: string) => void;
}

/* Excluded from this release type: NavigationPayload */

/* Excluded from this release type: NetworkPayload */

/* Excluded from this release type: NetworkStatus */

/* Excluded from this release type: NetworkStatusCallback */

/* Excluded from this release type: NetworkStatusDependencies */

/* Excluded from this release type: nextFrame */

/**
 * Creates a promise that resolves on the next animation frame
 *
 * @returns Promise that resolves with the timestamp
 *
 * @example
 * ```typescript
 * // Wait for next frame before measuring
 * await nextFrame();
 * const rect = element.getBoundingClientRect();
 *
 * // Chain multiple frame waits
 * await nextFrame();
 * element.classList.add('animate');
 * await nextFrame();
 * element.classList.add('visible');
 * ```
 */
declare function nextFrame_2(): Promise<number>;

/* Excluded from this release type: NodeKey */

/**
 * Registers a global error handler for all action errors
 *
 * This handler is called for every action error, regardless of whether
 * the action has its own onError callback. Useful for analytics, logging,
 * or global error UI.
 *
 * @param handler - The error handler function
 * @returns A function to unregister the handler
 *
 * @example
 * ```typescript
 * const unsubscribe = onActionError((error, descriptor) => {
 *     analytics.track('action_error', {
 *         action: descriptor.action,
 *         status: error.status
 *     });
 *
 *     if (error.isAuthError) {
 *         navigate('/login');
 *     }
 * });
 * ```
 */
export declare function onActionError(handler: GlobalActionErrorHandler): () => void;

/* Excluded from this release type: once */

/**
 * Executes a function only once, caching the result
 *
 * @param fn - Function to execute once
 * @returns Wrapped function that returns cached result
 *
 * @example
 * ```typescript
 * const getConfig = once(async () => {
 *     console.log('Fetching config...');
 *     return await fetch('/api/config').then(r => r.json());
 * });
 *
 * // First call fetches
 * const config1 = await getConfig(); // Logs "Fetching config..."
 *
 * // Subsequent calls return cached result
 * const config2 = await getConfig(); // No log, returns cached
 * ```
 */
declare function once_2<T>(fn: () => T): () => T;

/* Excluded from this release type: onCleanup */

/**
 * Register a cleanup function to be called when navigating away from the page
 * or when an element is removed from the DOM.
 *
 * @param fn - Cleanup function to call
 * @param scope - Optional element to scope the cleanup to. If provided, cleanup
 *                runs when this element is removed from DOM. If not provided,
 *                cleanup runs on page navigation.
 *
 * @example
 * ```ts
 * // Page-level cleanup (runs on navigation)
 * const interval = setInterval(checkForUpdates, 5000);
 * onCleanup(() => clearInterval(interval));
 *
 * // Element-scoped cleanup (runs when element is removed)
 * const modal = refs.modal;
 * modal.addEventListener('close', handleClose);
 * onCleanup(() => modal.removeEventListener('close', handleClose), modal);
 * ```
 */
declare function onCleanup_2(fn: CleanupFn, scope?: Element): void;

/* Excluded from this release type: OpenModalOptions */

/* Excluded from this release type: PageContext */

/* Excluded from this release type: PageContextOptions */

/* Excluded from this release type: PageLoadScrollOptions */

/* Excluded from this release type: PageViewPayload */

/* Excluded from this release type: partial */

/**
 * Gets a handle for a server-side partial by name.
 * The partial must have a data-partial attribute matching the name.
 *
 * @param name - The partial name (matches data-partial attribute)
 * @returns A handle for reloading the partial
 *
 * @example
 * ```html
 * <div data-partial="cart-summary" data-partial-src="/partials/cart">
 *   <!-- Server-rendered content -->
 * </div>
 * ```
 * ```ts
 * partial('cart-summary').reload({ highlight: 'new-item' });
 * ```
 *
 * @example
 * ```html
 * <!-- Level 1: Root refresh with scope preservation -->
 * <div data-partial="status" pp-refresh-root class="dynamic-class">
 *   ...
 * </div>
 * ```
 *
 * @example
 * ```html
 * <!-- Level 2: Only declared attributes update -->
 * <div data-partial="counter" pp-own-attrs="class,data-count">
 *   ...
 * </div>
 * ```
 */
declare function partial_2(name: string): PartialHandle;

/**
 * Handle for interacting with a server-side partial.
 */
export declare interface PartialHandle {
    /** The container element for this partial */
    element: HTMLElement | null;
    /** Reload the partial from the server */
    reload(data?: Record<string, string | number | boolean>): Promise<void>;
    /** Reload with fine-grained options */
    reloadWithOptions(options: PartialReloadOptions): Promise<void>;
}

/**
 * Options for partial reload with fine-grained control.
 */
declare interface PartialReloadOptions {
    /** Query parameters to pass to the server */
    data?: Record<string, string | number | boolean>;
    /** Override the detected refresh level */
    level?: RefreshLevel;
    /** Override owned attributes for Level 2 (comma-separated) */
    ownedAttrs?: string[];
}

/* Excluded from this release type: PartialRenderPayload */

/* Excluded from this release type: PatchTarget */

/**
 * The unified Piko namespace providing all frontend APIs.
 *
 * Organised into logical groups for better discoverability:
 * - Root level: Most commonly used functions (refs, partial, bus, onCleanup)
 * - `piko.nav`: Navigation and routing
 * - `piko.form`: Form handling and validation
 * - `piko.ui`: Loading states and retry logic
 * - `piko.event`: Event dispatching and listening
 * - `piko.partials`: Partial reload coordination
 * - `piko.sse`: Server-Sent Events
 * - `piko.timing`: Debounce, throttle, and timing utilities
 * - `piko.util`: Advanced utilities (visibility, mutations, etc.)
 * - `piko.trace`: Debugging and performance tracing
 * - `piko.autoRefreshObserver`: Declarative auto-refresh management
 * - `piko.context`: Page context access
 *
 * @example
 * ```typescript
 * // Navigation
 * piko.nav.navigate('/products');
 * const route = piko.nav.current();
 *
 * // Form handling
 * const data = piko.form.data('#checkout-form');
 * const result = piko.form.validate('#signup-form', rules);
 *
 * // Events
 * piko.event.dispatch('cart-icon', 'item:added', { count: 5 });
 * const unsub = piko.event.listen('*', 'user:logout', handler);
 *
 * // Partials
 * await piko.partials.reload('cart-summary');
 * piko.partials.autoRefresh('notifications', { interval: 30000 });
 * ```
 *
 * @since 1.0.0
 */
declare global {
namespace piko {
    /**
     * Global refs proxy for accessing elements by p-ref attribute.
     *
     * Elements are lazily queried when accessed. Returns null if not found.
     *
     * @example
     * ```typescript
     * // Access element with p-ref="submit-btn"
     * piko.refs.submitBtn?.click();
     *
     * // Check if element exists
     * if (piko.refs.modal) {
     *     piko.refs.modal.classList.add('open');
     * }
     * ```
     *
     * @see piko.createRefs - For scoped refs
     * @since 1.0.0
     */
    const refs: Record<string, HTMLElement | null>;
    /**
     * Creates a scoped refs proxy for a container element.
     *
     * Useful when you need refs within a specific part of the DOM,
     * such as within a partial or component.
     *
     * @param scope - The container element to scope queries to (default: document.body)
     * @returns A proxy that returns elements by their p-ref name
     *
     * @example
     * ```typescript
     * // Create refs scoped to a specific container
     * const modalRefs = piko.createRefs(document.querySelector('#modal'));
     * modalRefs.closeBtn?.addEventListener('click', closeModal);
     * ```
     *
     * @see piko.refs - For global refs
     * @since 1.0.0
     */
    const createRefs: typeof createRefs_2;
    /**
     * Gets a handle for a server-side partial by name.
     *
     * The partial must have a data-partial attribute matching the name.
     * Returns a handle with methods to reload the partial.
     *
     * @param name - The partial name (matches data-partial attribute)
     * @returns A handle for reloading the partial
     *
     * @example
     * ```typescript
     * // Basic reload
     * await piko.partial('cart-summary').reload();
     *
     * // Reload with data
     * await piko.partial('product-list').reload({ category: 'electronics' });
     *
     * // Access the partial element
     * const el = piko.partial('sidebar').element;
     * ```
     *
     * @see piko.partials.reload - For more control over partial reloading
     * @since 1.0.0
     */
    const partial: typeof partial_2;
    /**
     * Event bus for cross-component communication.
     *
     * Provides a simple pub/sub mechanism for decoupled communication
     * between different parts of your application.
     *
     * @example
     * ```typescript
     * // Subscribe to an event
     * const unsub = piko.bus.on('cart:updated', (items) => {
     *     piko.partial('cart-summary').reload();
     * });
     *
     * // Emit an event
     * piko.bus.emit('cart:updated', { itemCount: 5 });
     *
     * // Subscribe once
     * piko.bus.once('user:login', (user) => {
     *     console.log('User logged in:', user.name);
     * });
     *
     * // Cleanup
     * piko.onCleanup(unsub);
     * ```
     *
     * @since 1.0.0
     */
    const bus: {
        emit(event: string, data?: unknown): void;
        on(event: string, handler: (data: unknown) => void): () => void;
        once(event: string, handler: (data: unknown) => void): () => void;
        off(event?: string): void;
    };
    /**
     * Registers a cleanup function to run on page navigation or element removal.
     *
     * Use this to clean up event listeners, intervals, subscriptions, etc.
     *
     * @param fn - Cleanup function to call
     * @param scope - Optional element to scope the cleanup to
     *
     * @example
     * ```typescript
     * // Page-level cleanup (runs on navigation)
     * const interval = setInterval(checkUpdates, 5000);
     * piko.onCleanup(() => clearInterval(interval));
     *
     * // Element-scoped cleanup (runs when element is removed)
     * const modal = piko.refs.modal;
     * modal.addEventListener('close', handleClose);
     * piko.onCleanup(() => modal.removeEventListener('close', handleClose), modal);
     * ```
     *
     * @since 1.0.0
     */
    const onCleanup: typeof onCleanup_2;
    /**
     * Navigation and routing utilities.
     *
     * @example
     * ```typescript
     * // Navigate to a URL
     * await piko.nav.navigate('/products/123');
     *
     * // Get current route info
     * const route = piko.nav.current();
     * console.log(route.path, route.query);
     *
     * // Build URLs with query params
     * const url = piko.nav.buildUrl('/search', { q: 'piko', page: '2' });
     * ```
     */
    export namespace nav {
        /**
         * Navigates to a new URL using SPA navigation.
         * @since 1.0.0
         */
        const navigate: typeof navigate_2;
        /**
         * Navigates back in history.
         * @since 1.0.0
         */
        const back: typeof goBack_2;
        /**
         * Navigates forward in history.
         * @since 1.0.0
         */
        const forward: typeof goForward_2;
        /**
         * Navigates to a specific point in history.
         * @since 1.0.0
         */
        const go: typeof go_2;
        /**
         * Gets information about the current route.
         * @since 1.0.0
         */
        const current: typeof currentRoute_2;
        /**
         * Builds a URL with query parameters.
         * @since 1.0.0
         */
        const buildUrl: typeof buildUrl_2;
        /**
         * Updates query parameters without full navigation.
         * @since 1.0.0
         */
        const updateQuery: typeof updateQuery_2;
        /**
         * Registers a navigation guard.
         * @since 1.0.0
         */
        const guard: typeof registerNavigationGuard_2;
        /**
         * Checks if the current path matches a pattern.
         * @since 1.0.0
         */
        const matchPath: typeof matchPath_2;
        /**
         * Extracts path parameters from the current URL.
         * @since 1.0.0
         */
        const extractParams: typeof extractParams_2;
    }
    /**
     * Form handling and validation utilities.
     *
     * @example
     * ```typescript
     * // Get form data
     * const data = piko.form.data('#checkout');
     * console.log(data.toObject());
     *
     * // Validate form
     * const result = piko.form.validate('#signup', {
     *     email: { required: true, format: 'email' }
     * });
     * ```
     */
    export namespace form {
        /**
         * Creates a FormDataHandle for easy form data access.
         * @since 1.0.0
         */
        const data: typeof formData_2;
        /**
         * Validates a form against a set of rules.
         * @since 1.0.0
         */
        const validate: typeof validate_2;
        /**
         * Resets a form to its initial state.
         * @since 1.0.0
         */
        const reset: typeof resetForm_2;
        /**
         * Sets form field values programmatically.
         * @since 1.0.0
         */
        const setValues: typeof setFormValues_2;
    }
    /**
     * UI state management utilities for loading states and retry logic.
     *
     * @example
     * ```typescript
     * // Show loading state while fetching
     * const result = await piko.ui.loading('#submit-btn', fetchData());
     *
     * // Retry failed operations
     * const data = await piko.ui.withRetry(() => fetch('/api/data'));
     * ```
     */
    export namespace ui {
        /**
         * Wraps a promise with automatic loading state management.
         * @since 1.0.0
         */
        const loading: typeof loading_2;
        /**
         * Shows a loading indicator while a function executes.
         * @since 1.0.0
         */
        const withLoading: typeof withLoading_2;
        /**
         * Wraps an async function with retry logic.
         * @since 1.0.0
         */
        const withRetry: typeof withRetry_2;
    }
    /**
     * Event dispatching and listening utilities.
     *
     * @example
     * ```typescript
     * // Dispatch event to an element
     * piko.event.dispatch('cart-icon', 'item:added', { count: 5 });
     *
     * // Listen for events
     * const unsub = piko.event.listen('*', 'user:logout', handler);
     * ```
     */
    export namespace event {
        /**
         * Dispatches a custom event to a target element.
         * @since 1.0.0
         */
        const dispatch: typeof dispatch_2;
        /**
         * Listens for custom events on a target element.
         * @since 1.0.0
         */
        const listen: typeof listen_2;
        /**
         * Listens for an event once, then automatically unsubscribes.
         * @since 1.0.0
         */
        const listenOnce: typeof listenOnce_2;
        /**
         * Creates a promise that resolves when an event is received.
         * @since 1.0.0
         */
        const waitFor: typeof waitForEvent_2;
    }
    /**
     * Partial reload coordination utilities.
     *
     * @example
     * ```typescript
     * // Reload a single partial
     * await piko.partials.reload('cart-summary');
     *
     * // Reload multiple partials in parallel
     * await piko.partials.reloadGroup(['header', 'sidebar']);
     *
     * // Set up auto-refresh
     * piko.partials.autoRefresh('notifications', { interval: 30000 });
     * ```
     */
    export namespace partials {
        /**
         * Reloads a single partial with retry and debounce support.
         * @since 1.0.0
         */
        const reload: typeof reloadPartial_2;
        /**
         * Reloads multiple partials in parallel or sequential order.
         * @since 1.0.0
         */
        const reloadGroup: typeof reloadGroup_2;
        /**
         * Reloads partials in dependency order (cascade).
         * @since 1.0.0
         */
        const reloadCascade: typeof reloadCascade_2;
        /**
         * Sets up automatic refresh for a partial at specified intervals.
         * @since 1.0.0
         */
        const autoRefresh: typeof autoRefresh_2;
    }
    /**
     * Server-Sent Events (SSE) utilities.
     *
     * @example
     * ```typescript
     * // Subscribe to real-time updates
     * const unsub = piko.sse.subscribe('notifications', {
     *     onMessage: (data) => console.log('New notification:', data)
     * });
     * ```
     */
    export namespace sse {
        /**
         * Subscribes to server-sent events.
         * @since 1.0.0
         */
        const subscribe: typeof subscribeToUpdates_2;
        /**
         * Creates an SSE subscription with state tracking.
         * @since 1.0.0
         */
        const create: typeof createSSESubscription_2;
    }
    /**
     * Timing utilities for rate limiting and scheduling.
     *
     * @example
     * ```typescript
     * // Debounce input
     * const search = piko.timing.debounce(doSearch, 300);
     *
     * // Throttle scroll handler
     * const onScroll = piko.timing.throttle(handleScroll, 100);
     * ```
     */
    export namespace timing {
        /**
         * Creates a debounced version of a function.
         * @since 1.0.0
         */
        const debounce: typeof debounce_2;
        /**
         * Creates a throttled version of a function.
         * @since 1.0.0
         */
        const throttle: typeof throttle_2;
        /**
         * Creates a debounced version of an async function.
         * @since 1.0.0
         */
        const debounceAsync: typeof debounceAsync_2;
        /**
         * Creates a throttled version of an async function.
         * @since 1.0.0
         */
        const throttleAsync: typeof throttleAsync_2;
        /**
         * Creates a timeout promise that can be cancelled.
         * @since 1.0.0
         */
        const timeout: typeof timeout_2;
        /**
         * Polls a function at specified intervals.
         * @since 1.0.0
         */
        const poll: typeof poll_2;
        /**
         * Returns a promise that resolves on the next animation frame.
         * @since 1.0.0
         */
        const nextFrame: typeof nextFrame_2;
        /**
         * Waits for multiple animation frames.
         * @since 1.0.0
         */
        const waitFrames: typeof waitFrames_2;
    }
    /**
     * Advanced utilities for visibility, mutations, and async operations.
     *
     * @example
     * ```typescript
     * // Lazy load when visible
     * piko.util.whenVisible('#lazy-section', loadContent);
     *
     * // Create cancellable operation
     * const op = piko.util.withAbortSignal(async (signal) => {
     *     const res = await fetch('/api/data', { signal });
     *     return res.json();
     * });
     * ```
     */
    export namespace util {
        /**
         * Executes a callback when an element becomes visible.
         * @since 1.0.0
         */
        const whenVisible: typeof whenVisible_2;
        /**
         * Creates a cancellable async operation.
         * @since 1.0.0
         */
        const withAbortSignal: typeof withAbortSignal_2;
        /**
         * Watches for DOM mutations on an element.
         * @since 1.0.0
         */
        const watchMutations: typeof watchMutations_2;
        /**
         * Executes a function when the browser is idle.
         * @since 1.0.0
         */
        const whenIdle: typeof whenIdle_2;
        /**
         * Creates a deferred promise with external resolve/reject.
         * @since 1.0.0
         */
        const deferred: typeof deferred_2;
        /**
         * Creates a function that only executes once.
         * @since 1.0.0
         */
        const once: typeof once_2;
    }
    /**
     * Debugging and performance tracing utilities.
     *
     * @example
     * ```typescript
     * // Enable tracing
     * piko.trace.enable({ partials: true, events: true });
     *
     * // Log custom trace entry
     * piko.trace.log('custom-operation', { data: 'value' });
     *
     * // Get metrics
     * console.log(piko.trace.getMetrics());
     * ```
     */
    export namespace trace {
        /**
         * Enables tracing with optional configuration.
         * @since 1.0.0
         */
        const enable: (config?: Partial<TraceConfig>) => void;
        /**
         * Disables tracing.
         * @since 1.0.0
         */
        const disable: () => void;
        /**
         * Checks if tracing is enabled.
         * @since 1.0.0
         */
        const isEnabled: () => boolean;
        /**
         * Clears all trace entries.
         * @since 1.0.0
         */
        const clear: () => void;
        /**
         * Gets all trace entries.
         * @since 1.0.0
         */
        const getEntries: () => TraceEntry[];
        /**
         * Gets aggregated metrics from trace entries.
         * @since 1.0.0
         */
        const getMetrics: () => Record<string, TraceMetrics>;
        /**
         * Logs a custom trace entry.
         * @since 1.0.0
         */
        const log: typeof traceLog_2;
        /**
         * Wraps an async function with timing trace.
         * @since 1.0.0
         */
        export function async<T>(name: string, fn: () => Promise<T>): Promise<T>;
    }
    /**
     * Declarative auto-refresh management for data-auto-refresh elements.
     *
     * @example
     * ```typescript
     * // Initialize observer
     * piko.autoRefreshObserver.init();
     *
     * // Stop all active refreshers
     * piko.autoRefreshObserver.stopAll();
     * ```
     */
    export namespace autoRefreshObserver {
        /**
         * Initializes the auto-refresh observer.
         * @since 1.0.0
         */
        const init: typeof initAutoRefreshObserver_2;
        /**
         * Stops all active auto-refreshers.
         * @since 1.0.0
         */
        const stopAll: typeof stopAllAutoRefreshers_2;
        /**
         * Gets the count of active auto-refreshers.
         * @since 1.0.0
         */
        const getActiveCount: typeof getActiveRefresherCount_2;
    }
    /**
     * Page context access utilities.
     *
     * @example
     * ```typescript
     * const ctx = piko.context.get();
     * console.log(ctx.pageId);
     * ```
     */
    export namespace context {
        /**
         * Gets the global page context.
         * @since 1.0.0
         */
        const get: typeof getGlobalPageContext;
    }
}

type PKEventListener = (event: CustomEvent) => void;

/**
 * Lifecycle callbacks that can be registered for a PK partial instance.
 * Mirrors the PKC lifecycle API for consistency.
 */
interface PKLifecycleCallbacks {
    onConnected?: VoidCallback;
    onDisconnected?: VoidCallback;
    onBeforeRender?: VoidCallback;
    onAfterRender?: VoidCallback;
    onUpdated?: UpdatedCallback;
}

/**
 * PK Navigation - Programmatic navigation utilities for PK files
 *
 * Provides helpers for SPA navigation and route information.
 *
 * @example
 * ```typescript
 * // Navigate programmatically
 * await navigate('/products/123');
 *
 * // Navigate with options
 * await navigate('/dashboard', { replace: true, scroll: false });
 *
 * // Get current route info
 * const route = currentRoute();
 * console.log(route.path);   // '/products'
 * console.log(route.query);  // { category: 'electronics' }
 * ```
 */
interface PKNavigateOptions {
    /** Replace current history entry instead of pushing (default: false) */
    replace?: boolean;
    /** Scroll to top after navigation (default: true) */
    scroll?: boolean;
    /** State object to pass to history.pushState/replaceState */
    state?: unknown;
    /** Skip the PPFramework navigation and do a full page load */
    fullReload?: boolean;
}

/**
 * PK Tracer - Opt-in tracing for debugging
 */
class PKTracer {
    private enabled;
    private config;
    private entries;
    private maxEntries;
    /**
     * Enable tracing with optional configuration
     */
    enable(config?: Partial<TraceConfig>): void;
    /**
     * Disable tracing
     */
    disable(): void;
    /**
     * Check if tracing is enabled
     */
    isEnabled(): boolean;
    /**
     * Clear all trace entries
     */
    clear(): void;
    /**
     * Get all trace entries
     */
    getEntries(): TraceEntry[];
    /**
     * Get aggregated metrics by name
     */
    getMetrics(): Record<string, TraceMetrics>;
    /**
     * Add a trace entry
     */
    private addEntry;
    /**
     * Trace a partial reload
     */
    tracePartialReload(name: string, duration: number, args?: Record<string, unknown>): void;
    /**
     * Trace an event emission
     */
    traceEvent(eventName: string, source: string, payload?: unknown): void;
    /**
     * Trace a handler execution
     */
    traceHandler(handlerName: string, duration: number, result?: unknown): void;
    /**
     * Trace an SSE connection event
     */
    traceSSE(url: string, event: 'connect' | 'disconnect' | 'message' | 'error', data?: unknown): void;
}

/* Excluded from this release type: poll */

/**
 * Polls a function at regular intervals until a condition is met
 *
 * @param fn - Function to poll
 * @param options - Polling configuration
 * @returns Function to stop polling
 *
 * @example
 * ```typescript
 * // Poll until condition is true
 * const stop = poll(
 *     () => fetch('/api/job/123').then(r => r.json()),
 *     {
 *         interval: 2000,
 *         until: (result) => result.status === 'complete',
 *         onPoll: (result, attempt) => {
 *             console.log(`Poll ${attempt}: ${result.status}`);
 *         },
 *         onStop: (reason) => {
 *             console.log(`Stopped: ${reason}`);
 *         }
 *     }
 * );
 *
 * // Stop manually
 * setTimeout(stop, 30000);
 * ```
 */
function poll_2<T>(fn: () => T | Promise<T>, options: PollingOptions): () => void;

/**
 * Configuration options for poll().
 */
interface PollingOptions {
    /** Polling interval in milliseconds. */
    interval: number;
    /** Stop polling when this returns true. */
    until?: () => boolean | Promise<boolean>;
    /** Maximum number of polls (default: unlimited). */
    maxAttempts?: number;
    /** Called on each poll with the result. */
    onPoll?: (result: unknown, attempt: number) => void;
    /** Called when polling stops. */
    onStop?: (reason: 'condition' | 'maxAttempts' | 'manual') => void;
}

/** Function that applies a behaviour to a PPElement component. */
type PPBehavior = (component: PPElement) => void;

/**
 * Base class for all Piko web components
 */
class PPElement extends HTMLElement {
    static propTypes?: Record<string, PropTypeDefinition>;
    static enabledBehaviors: string[];
    static formAssociated: boolean;
    private _propTypeRegistry;
    private _stateManager;
    private _formAssociation;
    private _behaviourApplicator;
    private _shadowDOMService;
    private _slotManager;
    private _lifecycleManager;
    private _attributeSyncService;
    private _renderScheduler;
    private _defaults?;
    refs: Record<string, Node>;
    protected get oldVDOM(): VirtualNode | null;
    protected get renderScheduled(): boolean;
    protected set renderScheduled(_value: boolean);
    protected get defaults(): Record<string, unknown>;
    protected get changedPropsSet(): Set<string>;
    constructor();
    private _initServices;
    /** Compute and cache default values from propTypes */
    private _getDefaults;
    static get observedAttributes(): string[];
    static get css(): string | undefined;
    get $$ctx(): StateContext | undefined;
    get internals(): ElementInternals | undefined;
    get state(): Record<string, unknown> | undefined;
    setState(partialState: Record<string, unknown>): void;
    addOnConnected(callback: () => void): void;
    addOnDisconnected(callback: () => void): void;
    addOnBeforeRender(callback: () => void): void;
    addOnAfterRender(callback: () => void): void;
    addOnUpdated(callback: (changedProperties: Set<string>) => void): void;
    getSlottedElements(slotName?: string): Element[];
    attachSlotListener(slotName: string, callback: SlotChangeCallback): void;
    hasSlotContent(slotName?: string): boolean;
    renderVDOM(): VirtualNode;
    render(): void;
    scheduleRender(): void;
    init(optsFromInstance: StateContext): void;
    connectedCallback(): void;
    disconnectedCallback(): void;
    attributeChangedCallback(attributeName: string, _oldValue: string | null, newValue: string | null): void;
    protected onConnected(): void;
    protected onDisconnected(): void;
    protected onBeforeRender(): void;
    protected onAfterRender(): void;
    protected onUpdated(_changedProperties: Set<string>): void;
    protected applyHtmlAttributeToState(propertyName: string, attributeValue: string | null): void;
    protected reflectStatePropertyToAttribute(propertyName: string, propertyValue: unknown): void;
    protected translateAttributeValue(typeHint: string, attributeValue: string | null, propertyName: string, isNullable?: boolean): unknown;
    protected attributeNameToPropertyName(attributeName: string): string;
    static propertyNameToAttributeName(propertyName: string): string;
}

const PPFramework: PPFrameworkInstance;

interface PPFrameworkInstance {
    loadedModuleScripts: Set<string>;
    navigating: boolean;
    loaderElement: HTMLDivElement | null;
    currentAbortController: AbortController | null;
    globalConfig: PPFrameworkOptions;
    init(options?: PPFrameworkOptions): void;
    navigateTo(targetUrl: string, evt?: Event, options?: NavigateOptions): Promise<void>;
    remoteRender(options: RemoteRenderOptions): Promise<void>;
    /**
     * Dispatch a server action from compiled template event handlers.
     * Collects form data from the element's closest form, builds an
     * ActionDescriptor, and dispatches through the ActionExecutor lifecycle.
     *
     * This is an internal method called by compiler-generated code for
     * action.namespace.Name() syntax in p-on directives. Application code
     * should use the typed action functions from actions.gen.ts instead.
     *
     * @param actionName - The registered action name (e.g., "contact.send")
     * @param element - The element that triggered the event
     * @param event - The original DOM event
     */
    dispatchAction(actionName: string, element: HTMLElement, event?: Event): void;
    /**
     * Call a server action programmatically and return the response.
     * Does NOT automatically execute helpers - the caller is responsible for
     * processing them.
     *
     * @param actionName - The name of the action to call
     * @param payload - Optional JSON payload to send with the request
     * @returns Promise resolving to the ActionResponse
     */
    callAction(actionName: string, payload?: Record<string, unknown>): Promise<DirectCallResponse>;
    buildRemoteUrl(base: string, args: Record<string, string | number>): string;
    addFragmentQuery(urlValue: string): string;
    isSameDomain(loc: Location | HTMLAnchorElement): boolean;
    /**
     * Transform an asset source path by prepending the asset serve path.
     * Used by piko:img and piko:svg components with dynamic :src bindings.
     * Paths that are already absolute URLs or start with / are not transformed.
     * The optional moduleName parameter is used to resolve @/ aliases.
     */
    assetSrc(src: string, moduleName?: string): string;
    toggleLoader(isVisible: boolean): void;
    updateProgressBar(percentValue: number): void;
    displayError(msg: string): void;
    createLoaderIndicator(color: string): void;
    loadModuleScripts(doc: Document): void;
    patchPartial(htmlString: string, cssSelector: string): void;
    openModalIfAvailable(options: ModalRequestOptions): Promise<void>;
    executeHelper(event: Event, actionString: string, element: HTMLElement): void;
    executeServerHelper(name: string, args: unknown[], triggerElement: HTMLElement, event?: Event): void;
    eventBus: EventBus;
    hooks: HooksAPI;
    registerHelper(name: string, helper: PPHelper): void;
    readonly isOnline: boolean;
    getModuleConfig<T = unknown>(moduleName: string): T | null;
}

/**
 * Configuration options for initialising PPFramework.
 */
interface PPFrameworkOptions {
    /** Colour for the loading indicator bar. */
    loaderColor?: string;
    /** Callback invoked before each navigation. */
    beforeNavigate?: (targetUrl: string) => void;
    /** Callback invoked after each navigation completes. */
    afterNavigate?: (targetUrl: string) => void;
}

/* Excluded from this release type: PPHelper */

/**
 * Shared types for PPElement services
 */
/** Supported property types for attribute coercion */
type PropType = "string" | "number" | "boolean" | "array" | "object" | "json" | "any";

/** Property type definition for PPElement components. */
interface PropTypeDefinition {
    /** The property type for attribute coercion. */
    type?: PropType;
    /** Default value for the property. */
    default?: unknown;
    /** Whether to reflect the property value to an HTML attribute. */
    reflectToAttribute?: boolean;
    /** For array types, the type of items in the array. */
    itemType?: string;
    /** For map types, the key and value type definitions. */
    mapDefinition?: {
        keyType: string;
        valueType: string;
    };
    /** Whether the property can be null. */
    nullable?: boolean;
}

/**
 * Reactivity System - Proxy-based reactive state management
 */
/**
 * Context for reactive proxies to communicate with the component.
 */
interface ReactiveContext {
    /** Function to schedule a re-render when state changes. */
    scheduleRender?: () => void;
    /** Set of property names that have changed. */
    changedPropsSet?: Set<string>;
}

/**
 * PK Partial - Server-side partial reload functionality
 *
 * Supports graduated refresh levels:
 * - Level 0 (Default): Children only, root attrs preserved
 * - Level 1 (pp-refresh-root): Root refreshed with CSS scope preservation
 * - Level 2 (pp-own-attrs): Only declared attrs update, others preserved
 * - Level 3 (pp-no-refresh-attrs): All attrs update except listed (handled by morpher)
 */
type RefreshLevel = 0 | 1 | 2 | 3;

/* Excluded from this release type: refs */

/* Excluded from this release type: registerActionFunction */

/**
 * Registers a behavior for use with PPElement components.
 * Behaviours are applied to components via the static enabledBehaviors property.
 *
 * @param name - The name to register the behaviour under.
 * @param setupFunction - The function to run when applying the behaviour.
 */
function registerBehavior(name: string, setupFunction: PPBehavior): void;

/**
 * Registers a helper function for use in templates.
 *
 * Helpers are callable from p-on:* attributes in HTML templates.
 *
 * @param name - The name used to reference the helper in templates.
 * @param setupFunction - The helper function implementation.
 */
function RegisterHelper(name: string, setupFunction: PPHelper): void;

/* Excluded from this release type: _registerLifecycle */

/* Excluded from this release type: registerNavigationGuard */

/**
 * Registers a navigation guard
 *
 * Guards can intercept navigation before it happens and optionally cancel it.
 *
 * @param guard - Guard object with beforeNavigate and/or afterNavigate callbacks
 * @returns Function to remove the guard
 *
 * @example
 * ```typescript
 * // Confirm before leaving a form
 * const removeGuard = registerNavigationGuard({
 *     beforeNavigate: (to, from) => {
 *         if (formHasChanges()) {
 *             return confirm('Leave without saving?');
 *         }
 *         return true;
 *     },
 *     afterNavigate: (to, from) => {
 *         console.log(`Navigated from ${from} to ${to}`);
 *     }
 * });
 *
 * // Remove guard when no longer needed
 * onCleanup(removeGuard);
 * ```
 */
function registerNavigationGuard_2(guard: NavigationGuard): () => void;

/**
 * Register the piko-svg-inline custom element.
 * Safe to call multiple times - will only register once.
 */
function registerPikoSvgInline(): void;

/* Excluded from this release type: reloadCascade */

/**
 * Reloads partials in dependency order (parent first, then children)
 *
 * @example
 * ```typescript
 * await reloadCascade({
 *     name: 'filters',
 *     children: [
 *         { name: 'chart' },
 *         {
 *             name: 'table',
 *             children: [{ name: 'pagination' }]
 *         }
 *     ]
 * });
 * ```
 */
function reloadCascade_2(tree: CascadeNode, options?: CascadeOptions): Promise<void>;

/* Excluded from this release type: reloadGroup */

/**
 * Reloads multiple partials in parallel or sequential mode
 *
 * @example
 * ```typescript
 * // Parallel reload (default)
 * await reloadGroup(['chart', 'table', 'summary']);
 *
 * // Sequential reload
 * await reloadGroup(['filters', 'results'], { mode: 'sequential' });
 *
 * // With progress tracking
 * await reloadGroup(['a', 'b', 'c'], {
 *     onProgress: (done, total) => console.log(`${done}/${total} complete`)
 * });
 * ```
 */
function reloadGroup_2(names: string[], options?: ReloadGroupOptions): Promise<void>;

/**
 * Configuration options for reloadGroup().
 */
interface ReloadGroupOptions {
    /** Arguments to pass to all partials. */
    args?: Record<string, unknown>;
    /** Reload mode: parallel (default) or sequential. */
    mode?: 'sequential' | 'parallel';
    /** Share same args across all partials. */
    shareArgs?: boolean;
    /** Auto-toggle pp-loading class. */
    loading?: boolean;
    /** Progress callback. */
    onProgress?: (completed: number, total: number) => void;
}

/**
 * PK Coordination - Island coordination helpers for multi-partial dashboards
 *
 * Provides helpers for coordinated partial reloads, auto-refresh, and cascade updates.
 */
/**
 * Configuration options for reloadPartial().
 */
interface ReloadOptions {
    /** Arguments to pass to the partial endpoint. */
    args?: Record<string, unknown>;
    /** Auto-toggle pp-loading class (default: true). */
    loading?: boolean;
    /** Show optimistic UI before server responds. */
    optimistic?: unknown;
    /** Called on successful reload. */
    onSuccess?: (html: string) => void;
    /** Called on reload error. */
    onError?: (error: Error) => void;
    /** Number of retry attempts (default: 0). */
    retry?: number;
    /** Debounce in milliseconds. */
    debounce?: number;
}

/* Excluded from this release type: reloadPartial */

/**
 * Reloads a single partial with enhanced options
 *
 * @example
 * ```typescript
 * // Simple reload
 * await reloadPartial('cart-summary');
 *
 * // With options
 * await reloadPartial('cart-summary', {
 *     args: { highlight: 'new-item' },
 *     loading: true,
 *     retry: 3
 * });
 *
 * // With debounce (useful for search inputs)
 * await reloadPartial('search-results', {
 *     args: { query: searchInput.value },
 *     debounce: 300
 * });
 * ```
 */
function reloadPartial_2(name: string, options?: ReloadOptions): Promise<void>;

/* Excluded from this release type: RemoteRenderer */

/* Excluded from this release type: RemoteRendererDependencies */

/* Excluded from this release type: RemoteRenderOptions */

/* Excluded from this release type: resetForm */

/**
 * Resets a form to its initial state
 *
 * @param selector - Form selector or HTMLFormElement
 *
 * @example
 * ```typescript
 * resetForm('#my-form');
 * ```
 */
function resetForm_2(selector: string | HTMLFormElement): void;

/* Excluded from this release type: resetGlobalPageContext */

/**
 * Retry backoff strategy
 */
type RetryBackoff = 'linear' | 'exponential';

/**
 * Retry configuration
 */
interface RetryConfig {
    /** Number of retry attempts */
    attempts: number;
    /** Backoff strategy (default: exponential) */
    backoff?: RetryBackoff;
}

/**
 * Configuration options for the withRetry() function.
 */
interface RetryOptions {
    /** Number of retry attempts (default: 3). */
    attempts?: number;
    /** Backoff strategy: 'linear' or 'exponential' (default: 'exponential'). */
    backoff?: 'linear' | 'exponential';
    /** Initial delay in ms (default: 1000). */
    delay?: number;
    /** Maximum delay in ms (default: 30000). */
    maxDelay?: number;
    /** Called before each retry attempt. */
    onRetry?: (attempt: number, error: Error) => void;
    /** Condition to check if retry should happen (default: always retry). */
    shouldRetry?: (error: Error) => boolean;
}

/**
 * Result of a successful retry operation.
 */
interface RetryResult<T> {
    /** The successful result. */
    data: T;
    /** Number of attempts it took. */
    attempts: number;
}

interface RouteInfo {
    /** The pathname (e.g., '/products/123') */
    path: string;
    /** Query parameters as an object */
    query: Record<string, string>;
    /** Hash fragment without the # (e.g., 'section-1') */
    hash: string;
    /** Full URL */
    href: string;
    /** Origin (protocol + host) */
    origin: string;
    /** Get a specific query parameter */
    getParam(name: string): string | null;
    /** Check if a query parameter exists */
    hasParam(name: string): boolean;
    /** Get all values for a repeated query parameter */
    getParams(name: string): string[];
}

/* Excluded from this release type: Router */

/* Excluded from this release type: RouterConfig */

/* Excluded from this release type: RouterDependencies */

/* Excluded from this release type: _runPageCleanup */

/* Excluded from this release type: setFormValues */

/**
 * Sets form field values programmatically
 *
 * @param selector - Form selector or HTMLFormElement
 * @param values - Object with field names and values to set
 *
 * @example
 * ```typescript
 * setFormValues('#edit-user', {
 *     name: 'John Doe',
 *     email: 'john@example.com',
 *     role: 'admin'
 * });
 * ```
 */
function setFormValues_2(selector: string | HTMLFormElement, values: Record<string, unknown>): void;

/** Slot change callback function type */
type SlotChangeCallback = (elements: Element[]) => void;

/* Excluded from this release type: SpriteSheetManager */

/**
 * PK SSE - Server-Sent Events support for real-time updates
 *
 * Alternative to polling via autoRefresh. SSE provides real-time server push
 * with automatic reconnection and efficient resource usage.
 *
 * @example
 * ```typescript
 * // Simple subscription - reloads partial when server sends update
 * const unsubscribe = subscribeToUpdates('live-orders', {
 *     url: '/api/events/orders'
 * });
 *
 * // With custom message handler
 * const unsubscribe = subscribeToUpdates('notifications', {
 *     url: '/api/events/notifications',
 *     onMessage: (data) => {
 *         console.log('Received:', data);
 *         // Custom handling instead of auto-reload
 *     }
 * });
 *
 * // Stop listening
 * unsubscribe();
 * ```
 */
/**
 * Configuration options for SSE subscriptions.
 */
interface SSEOptions {
    /** SSE endpoint URL. */
    url: string;
    /** Custom message handler (overrides default partial reload). */
    onMessage?: (data: unknown) => void;
    /** Error handling: 'reconnect' (default) or 'stop'. */
    onError?: 'reconnect' | 'stop';
    /** Reconnection delay in ms (default: 3000). */
    reconnectDelay?: number;
    /** Maximum reconnection attempts (default: 10). */
    maxReconnects?: number;
    /** Event types to listen for (default: ['message']). */
    eventTypes?: string[];
    /** Called when connection opens. */
    onOpen?: () => void;
    /** Called when connection closes. */
    onClose?: () => void;
}

/**
 * Handle for an active SSE subscription.
 */
interface SSESubscription {
    /** Stops listening and closes the connection. */
    unsubscribe: () => void;
    /** Current connection state. */
    readonly state: 'connecting' | 'open' | 'closed' | 'error';
    /** Number of reconnection attempts. */
    readonly reconnectCount: number;
}

/** Context object passed to PPElement.init(). */
interface StateContext {
    /** The component's reactive state object. */
    state: Record<string, unknown>;
    /** Copy of the initial state for form reset. */
    $$initialState?: Record<string, unknown>;
    /** Callback fired when component connects to DOM. */
    onConnected?: () => void;
    /** Callback fired when component disconnects from DOM. */
    onDisconnected?: () => void;
    /** Callback fired before each render. */
    onBeforeRender?: () => void;
    /** Callback fired after each render. */
    onAfterRender?: () => void;
    /** Callback fired after properties change. */
    onUpdated?: (changedProperties: Set<string>) => void;
    /** Additional arbitrary properties. */
    [key: string]: unknown;
}

/* Excluded from this release type: stopAllAutoRefreshers */

/**
 * Stops all active auto-refreshers
 *
 * Useful for cleanup or testing.
 */
function stopAllAutoRefreshers_2(): void;

/* Excluded from this release type: subscribeToUpdates */

/**
 * Subscribes to Server-Sent Events for a partial
 *
 * When the server sends an event, the partial is automatically reloaded.
 * Alternatively, provide a custom onMessage handler to process events yourself.
 *
 * @param name - Partial name to reload on message
 * @param options - SSE configuration
 * @returns Cleanup function to stop listening
 */
function subscribeToUpdates_2(name: string, options: SSEOptions): () => void;

/* Excluded from this release type: SyncPartialCallbacks */

/* Excluded from this release type: SyncPartialManager */

/* Excluded from this release type: throttle */

/**
 * Creates a throttled version of a function that only executes
 * at most once per specified milliseconds.
 *
 * @param fn - Function to throttle
 * @param ms - Minimum interval in milliseconds
 * @returns Throttled function
 *
 * @example
 * ```ts
 * window.addEventListener('scroll', throttle(() => {
 *   // Handle scroll
 * }, 100));
 * ```
 */
function throttle_2<T extends (...args: unknown[]) => unknown>(fn: T, ms: number): (...args: Parameters<T>) => void;

/* Excluded from this release type: throttleAsync */

/**
 * Creates a throttled version of an async function
 *
 * The function will execute immediately on the first call, then ignore
 * subsequent calls until the delay has passed.
 *
 * @param fn - Function to throttle
 * @param delay - Minimum delay between executions in milliseconds
 * @returns Throttled function
 *
 * @example
 * ```typescript
 * const throttledSave = throttleAsync(async (data: Data) => {
 *     await saveToServer(data);
 * }, 1000);
 *
 * // First call executes immediately
 * throttledSave(data1);
 *
 * // These are ignored (within 1000ms)
 * throttledSave(data2);
 * throttledSave(data3);
 *
 * // After 1000ms, next call will execute
 * ```
 */
function throttleAsync_2<T extends unknown[], R>(fn: (...args: T) => Promise<R>, delay: number): (...args: T) => Promise<R | undefined>;

/* Excluded from this release type: timeout */

/**
 * Creates a timeout that returns a promise
 *
 * @param ms - Timeout duration in milliseconds
 * @returns Object with promise and cancel function
 *
 * @example
 * ```typescript
 * // Wait for 2 seconds
 * await timeout(2000).promise;
 *
 * // Cancellable timeout
 * const { promise, cancel } = timeout(5000);
 * setTimeout(cancel, 1000); // Cancel after 1 second
 *
 * try {
 *     await promise;
 *     console.log('5 seconds passed');
 * } catch (e) {
 *     console.log('Timeout was cancelled');
 * }
 * ```
 */
function timeout_2(ms: number): {
    promise: Promise<void>;
    cancel: () => void;
};

/* Excluded from this release type: trace */

/**
 * Global tracer instance
 */
const trace_2: PKTracer;

/* Excluded from this release type: traceAsync */

/**
 * PK Trace - Opt-in tracing for debugging island interactions
 *
 * Provides development-time tracing of partial reloads, events, and handlers.
 * Must be explicitly enabled via trace.enable().
 *
 * @example
 * ```typescript
 * // Enable tracing
 * trace.enable();
 *
 * // Enable with specific options
 * trace.enable({
 *     partialReloads: true,
 *     events: true,
 *     handlers: false
 * });
 *
 * // Log custom trace entry
 * traceLog('filter:changed', { value: 'electronics' });
 *
 * // Get metrics
 * const metrics = trace.getMetrics();
 * console.log(metrics['cart-summary']); // { count: 5, avgDuration: 42 }
 *
 * // Disable tracing
 * trace.disable();
 * ```
 */
/**
 * Configuration options for the tracer.
 */
interface TraceConfig {
    /** Trace partial reloads (default: true). */
    partialReloads: boolean;
    /** Trace event emissions and listeners (default: true). */
    events: boolean;
    /** Trace handler executions (default: true). */
    handlers: boolean;
    /** Trace SSE connections (default: true). */
    sse: boolean;
}

/**
 * A single trace log entry.
 */
interface TraceEntry {
    /** Entry type. */
    type: 'partial' | 'event' | 'handler' | 'sse';
    /** Entry name/identifier. */
    name: string;
    /** Duration in milliseconds (if applicable). */
    duration?: number;
    /** Timestamp when the entry was created. */
    timestamp: number;
    /** Additional metadata. */
    metadata?: Record<string, unknown>;
}

/* Excluded from this release type: traceLog */

/**
 * Convenience function for logging trace entries
 *
 * Only logs if tracing is enabled.
 */
function traceLog_2(name: string, data?: unknown): void;

/**
 * Aggregated metrics for a traced item.
 */
interface TraceMetrics {
    /** Number of times this item was traced. */
    count: number;
    /** Average duration in milliseconds. */
    avgDuration: number;
    /** Maximum duration in milliseconds. */
    maxDuration: number;
    /** Minimum duration in milliseconds. */
    minDuration: number;
}

type UpdatedCallback = (context?: unknown) => void;

/* Excluded from this release type: updateQuery */

/**
 * Updates query parameters without full navigation
 *
 * Useful for filters, pagination, etc.
 *
 * @param params - Parameters to update (null to remove)
 * @param options - Navigation options
 *
 * @example
 * ```typescript
 * // Add/update parameters
 * updateQuery({ page: '2', sort: 'price' });
 *
 * // Remove a parameter
 * updateQuery({ filter: null });
 *
 * // Replace history entry
 * updateQuery({ tab: 'settings' }, { replace: true });
 * ```
 */
function updateQuery_2(params: Record<string, string | null | undefined>, options?: PKNavigateOptions): Promise<void>;

/* Excluded from this release type: validate */

/**
 * Validates a form against a set of rules
 *
 * @param selector - Form selector or HTMLFormElement
 * @param rules - Validation rules by field name
 * @returns ValidationResult with isValid, errors, and helper methods
 *
 * @example
 * ```typescript
 * const result = validate('#signup-form', {
 *     username: {
 *         required: true,
 *         minLength: 3,
 *         maxLength: 20,
 *         pattern: /^[a-zA-Z0-9_]+$/,
 *         message: 'Username must be 3-20 alphanumeric characters'
 *     },
 *     email: {
 *         required: true,
 *         format: 'email'
 *     },
 *     password: {
 *         required: true,
 *         minLength: 8,
 *         custom: (value) => {
 *             if (!/[A-Z]/.test(String(value))) {
 *                 return 'Password must contain an uppercase letter';
 *             }
 *             return true;
 *         }
 *     },
 *     age: {
 *         min: 18,
 *         max: 120
 *     }
 * });
 *
 * if (!result.isValid) {
 *     result.focus(); // Focus first invalid field
 *     console.log(result.errors);
 * }
 * ```
 */
function validate_2(selector: string | HTMLFormElement, rules?: ValidationRules): ValidationResult;

interface ValidationResult {
    /** Whether all fields passed validation */
    isValid: boolean;
    /** Error messages by field name */
    errors: Record<string, string[]>;
    /** Focus the first invalid field */
    focus(): void;
    /** Get errors for a specific field */
    getErrors(field: string): string[];
    /** Check if a specific field has errors */
    hasError(field: string): boolean;
}

interface ValidationRule {
    /** Field is required */
    required?: boolean;
    /** Minimum length for strings */
    minLength?: number;
    /** Maximum length for strings */
    maxLength?: number;
    /** Minimum value for numbers */
    min?: number;
    /** Maximum value for numbers */
    max?: number;
    /** Regex pattern to match */
    pattern?: RegExp | string;
    /** Predefined format: 'email', 'url', 'phone', 'date' */
    format?: 'email' | 'url' | 'phone' | 'date';
    /** Custom validation function */
    custom?: (value: unknown) => boolean | string;
    /** Custom error message */
    message?: string;
}

interface ValidationRules {
    [field: string]: ValidationRule;
}

/* Excluded from this release type: VirtualNode */

/* Excluded from this release type: VirtualNodeBase */

type VoidCallback = () => void;

/* Excluded from this release type: waitForEvent */

/**
 * Creates a promise that resolves when an event is received
 *
 * Useful for async/await patterns with events.
 *
 * @param target - Target specification
 * @param eventName - Event name to wait for
 * @param timeout - Optional timeout in ms (rejects if exceeded)
 * @returns Promise that resolves with the event detail
 *
 * @example
 * ```typescript
 * // Wait for modal to close
 * await waitForEvent('modal', 'closed');
 *
 * // Wait with timeout
 * try {
 *     const result = await waitForEvent('form', 'validated', 5000);
 * } catch (e) {
 *     console.log('Validation timed out');
 * }
 * ```
 */
function waitForEvent_2<T = unknown>(target: string | HTMLElement | '*', eventName: string, timeout?: number): Promise<T>;

/* Excluded from this release type: waitFrames */

/**
 * Waits for multiple animation frames
 *
 * @param count - Number of frames to wait
 * @returns Promise that resolves after the frames
 *
 * @example
 * ```typescript
 * // Wait for 2 frames (useful for ensuring reflow)
 * element.style.opacity = '0';
 * await waitFrames(2);
 * element.style.opacity = '1';
 * element.style.transition = 'opacity 0.3s';
 * ```
 */
function waitFrames_2(count: number): Promise<void>;

/* Excluded from this release type: watchMutations */

/**
 * Watches for DOM mutations on an element
 *
 * @param target - Element selector, p-ref name, or Element
 * @param callback - Function to call on mutations
 * @param options - MutationObserver options
 * @returns Function to stop watching
 *
 * @example
 * ```typescript
 * // Watch for child changes
 * const stop = watchMutations('#container', (mutations) => {
 *     for (const mutation of mutations) {
 *         if (mutation.addedNodes.length > 0) {
 *             console.log('Children added');
 *         }
 *     }
 * });
 *
 * // Watch for attribute changes
 * const stop = watchMutations('#button', (mutations) => {
 *     console.log('Button attributes changed');
 * }, { attributes: true, childList: false });
 *
 * // Cleanup
 * onCleanup(stop);
 * ```
 */
function watchMutations_2(target: string | Element, callback: (mutations: MutationRecord[]) => void, options?: MutationWatchOptions): () => void;

/* Excluded from this release type: whenIdle */

/**
 * Runs a function when the document is idle
 *
 * Uses requestIdleCallback when available, falls back to setTimeout.
 *
 * @param fn - Function to run during idle time
 * @param options - RequestIdleCallback options
 * @returns Function to cancel
 *
 * @example
 * ```typescript
 * // Run non-critical work during idle time
 * const cancel = whenIdle(() => {
 *     analytics.sendEvents();
 * });
 *
 * // With timeout (run after 2s max)
 * const cancel = whenIdle(() => {
 *     prefetchImages();
 * }, { timeout: 2000 });
 * ```
 */
function whenIdle_2(fn: (deadline?: IdleDeadline) => void, options?: IdleRequestOptions): () => void;

/* Excluded from this release type: whenVisible */

/**
 * Executes a callback when an element becomes visible in the viewport
 *
 * Uses IntersectionObserver for efficient visibility detection.
 *
 * @param target - Element selector, p-ref name, or Element
 * @param callback - Function to call when visible
 * @param options - IntersectionObserver options
 * @returns Function to stop watching
 *
 * @example
 * ```typescript
 * // Basic usage - trigger once when visible
 * const stop = whenVisible('#lazy-image', (entry) => {
 *     loadImage(entry.target);
 * });
 *
 * // Trigger every time element enters/exits viewport
 * const stop = whenVisible('#video-player', (entry) => {
 *     if (entry.isIntersecting) {
 *         videoPlayer.play();
 *     } else {
 *         videoPlayer.pause();
 *     }
 * }, { once: false });
 *
 * // With threshold (50% visible)
 * const stop = whenVisible('#hero', () => {
 *     animateHero();
 * }, { threshold: 0.5 });
 *
 * // Stop watching
 * onCleanup(stop);
 * ```
 */
function whenVisible_2(target: string | Element, callback: (entry: IntersectionObserverEntry) => void, options?: WhenVisibleOptions): () => void;

/**
 * PK Advanced - Advanced utilities for PK files
 *
 * Provides helpers for visibility detection, cancellable operations,
 * and other advanced patterns.
 *
 * @example
 * ```typescript
 * // Lazy load when visible
 * const stop = whenVisible('#lazy-section', () => {
 *     loadHeavyContent();
 * });
 *
 * // Cancellable fetch
 * const { promise, abort } = withAbortSignal((signal) =>
 *     fetch('/api/data', { signal })
 * );
 *
 * // Cancel if needed
 * abort();
 * ```
 */
/**
 * Configuration options for whenVisible().
 */
interface WhenVisibleOptions {
    /** IntersectionObserver threshold (0-1, default: 0). */
    threshold?: number | number[];
    /** Root element for intersection (default: viewport). */
    root?: Element | null;
    /** Root margin (default: '0px'). */
    rootMargin?: string;
    /** Only trigger once, then disconnect (default: true). */
    once?: boolean;
}

/* Excluded from this release type: WindowOperations */

/* Excluded from this release type: withAbortSignal */

/**
 * Creates a cancellable async operation using AbortController
 *
 * @param fn - Async function that receives an AbortSignal
 * @returns Object with promise, abort function, and signal
 *
 * @example
 * ```typescript
 * // Cancellable fetch
 * const { promise, abort } = withAbortSignal((signal) =>
 *     fetch('/api/large-data', { signal }).then(r => r.json())
 * );
 *
 * // Cancel if user navigates away
 * onCleanup(abort);
 *
 * // Or cancel manually
 * setTimeout(abort, 5000); // Cancel after 5 seconds
 *
 * try {
 *     const data = await promise;
 * } catch (e) {
 *     if (e.name === 'AbortError') {
 *         console.log('Request was cancelled');
 *     }
 * }
 * ```
 */
function withAbortSignal_2<T>(fn: (signal: AbortSignal) => Promise<T>): AbortableOperation<T>;

/* Excluded from this release type: withLoading */

/**
 * Shows a loading indicator on an element while a function executes
 *
 * Similar to `loading` but accepts a function instead of a promise,
 * allowing for more complex operations.
 *
 * @param target - Element selector, p-ref name, or HTMLElement
 * @param fn - Async function to execute
 * @param options - Loading state options
 * @returns The function result
 *
 * @example
 * ```typescript
 * const result = await withLoading('#btn', async () => {
 *     const response = await fetch('/api/data');
 *     const data = await response.json();
 *     return processData(data);
 * }, { text: 'Processing...' });
 * ```
 */
function withLoading_2<T>(target: string | HTMLElement, fn: () => Promise<T>, options?: LoadingOptions): Promise<T>;

/* Excluded from this release type: withRetry */

/**
 * Wraps an async function with retry logic
 *
 * Automatically retries failed operations with configurable backoff.
 *
 * @param fn - Async function to retry
 * @param options - Retry configuration
 * @returns The successful result
 * @throws The last error if all attempts fail
 *
 * @example
 * ```typescript
 * // Basic retry with defaults (3 attempts, exponential backoff)
 * const data = await withRetry(() => fetch('/api/data').then(r => r.json()));
 *
 * // Custom retry configuration
 * const result = await withRetry(
 *     () => unreliableOperation(),
 *     {
 *         attempts: 5,
 *         backoff: 'linear',
 *         delay: 500,
 *         onRetry: (attempt, error) => {
 *             console.log(`Retry ${attempt}: ${error.message}`);
 *         }
 *     }
 * );
 *
 * // Conditional retry
 * const data = await withRetry(
 *     () => fetchWithTimeout(),
 *     {
 *         shouldRetry: (error) => error.name === 'TimeoutError'
 *     }
 * );
 * ```
 */
function withRetry_2<T>(fn: () => Promise<T>, options?: RetryOptions): Promise<T>;


}
