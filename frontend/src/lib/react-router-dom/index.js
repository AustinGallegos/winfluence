import {
  Children,
  createContext,
  createElement,
  isValidElement,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useRef,
  useState,
} from 'react';

const RouterContext = createContext(null);
const ParamsContext = createContext({});

const defaultLocation = {
  pathname: '',
  search: '',
  hash: '',
  state: undefined,
};

function getPathname() {
  return window.location.pathname;
}

function getSearch() {
  return window.location.search || '';
}

function getHash() {
  return window.location.hash || '';
}

function getHistoryState() {
  return window.history.state ?? null;
}

function createLocationFromWindow(stateOverride) {
  const stateValue = stateOverride !== undefined ? stateOverride : getHistoryState();
  return {
    pathname: getPathname(),
    search: getSearch(),
    hash: getHash(),
    state: stateValue,
  };
}

function normalizePath(path) {
  if (!path) return '';
  return path.replace(/(^\/+|\/+?$)/g, '');
}

function parsePathSegments(pathname) {
  if (!pathname) {
    return {
      pathname: '',
      search: '',
      hash: '',
    };
  }

  let path = pathname;
  let hash = '';
  let search = '';

  const hashIndex = path.indexOf('#');
  if (hashIndex !== -1) {
    hash = path.slice(hashIndex);
    path = path.slice(0, hashIndex);
  }

  const searchIndex = path.indexOf('?');
  if (searchIndex !== -1) {
    search = path.slice(searchIndex);
    path = path.slice(0, searchIndex);
  }

  return {
    pathname: path || '',
    search,
    hash,
  };
}

function resolveTo(to) {
  if (typeof to === 'string') {
    const { pathname, search, hash } = parsePathSegments(to);
    return {
      path: `${pathname}${search}${hash}`,
      location: {
        pathname,
        search,
        hash,
        state: undefined,
      },
    };
  }

  if (to && typeof to === 'object') {
    const {
      pathname = getPathname(),
      search = '',
      hash = '',
      state,
    } = to;

    const normalizedSearch = search && !search.startsWith('?') ? `?${search}` : search;
    const normalizedHash = hash && !hash.startsWith('#') ? `#${hash}` : hash;

    return {
      path: `${pathname}${normalizedSearch}${normalizedHash}`,
      location: {
        pathname,
        search: normalizedSearch,
        hash: normalizedHash,
        state,
      },
    };
  }

  return null;
}

function createLocation(entry, stateOverride) {
  if (!entry) {
    return { ...defaultLocation, state: stateOverride };
  }

  if (typeof entry === 'string') {
    const { pathname, search, hash } = parsePathSegments(entry);
    return {
      pathname,
      search,
      hash,
      state: stateOverride,
    };
  }

  const {
    pathname = '',
    search = '',
    hash = '',
    state,
  } = entry;

  return {
    pathname,
    search,
    hash,
    state: stateOverride !== undefined ? stateOverride : state,
  };
}

function matchPath(pattern, pathname) {
  if (pattern === '*' || pattern === undefined) {
    return { params: {} };
  }

  const cleanedPattern = normalizePath(pattern);
  const cleanedPathname = normalizePath(pathname);

  const patternSegments = cleanedPattern ? cleanedPattern.split('/') : [];
  const pathSegments = cleanedPathname ? cleanedPathname.split('/') : [];

  if (patternSegments.length !== pathSegments.length) {
    return null;
  }

  const params = {};
  for (let i = 0; i < patternSegments.length; i += 1) {
    const patternSegment = patternSegments[i];
    const pathSegment = pathSegments[i];
    if (patternSegment.startsWith(':')) {
      const key = patternSegment.slice(1);
      params[key] = decodeURIComponent(pathSegment);
      continue;
    }

    if (patternSegment !== pathSegment) {
      return null;
    }
  }

  return { params };
}

export function BrowserRouter({ children }) {
  const [location, setLocation] = useState(() => createLocationFromWindow());
  const paramsRef = useRef({});

  useEffect(() => {
    const handlePopState = (event) => {
      paramsRef.current = {};
      setLocation(createLocationFromWindow(event?.state));
    };

    window.addEventListener('popstate', handlePopState);
    return () => {
      window.removeEventListener('popstate', handlePopState);
    };
  }, []);

  const navigate = useCallback((to, options = {}) => {
    const resolved = resolveTo(to);
    if (!resolved) {
      return;
    }

    const { replace = false, state } = options;
    const nextState = state !== undefined ? state : resolved.location.state ?? null;

    if (replace) {
      window.history.replaceState(nextState, '', resolved.path);
    } else {
      window.history.pushState(nextState, '', resolved.path);
    }
    paramsRef.current = {};
    setLocation(createLocationFromWindow(nextState));
  }, []);

  const setParams = useCallback((params) => {
    paramsRef.current = params;
  }, []);

  const value = useMemo(
    () => ({
      location,
      navigate,
      setParams,
    }),
    [location, navigate, setParams],
  );

  return createElement(RouterContext.Provider, { value }, children);
}

export function MemoryRouter({ initialEntries = [''], children }) {
  const initialEntry = Array.isArray(initialEntries) && initialEntries.length > 0
    ? initialEntries[0]
    : '';
  const [location, setLocation] = useState(() => createLocation(initialEntry));
  const paramsRef = useRef({});

  const navigate = useCallback((to, options = {}) => {
    if (!to) {
      return;
    }

    if (typeof to !== 'string' && (typeof to !== 'object' || to === null)) {
      return;
    }

    const nextLocation = createLocation(to, options.state);
    paramsRef.current = {};
    setLocation(nextLocation);
  }, []);

  const setParams = useCallback((params) => {
    paramsRef.current = params;
  }, []);

  const value = useMemo(
    () => ({
      location,
      navigate,
      setParams,
    }),
    [location, navigate, setParams],
  );

  return createElement(RouterContext.Provider, { value }, children);
}

export function Routes({ children }) {
  const router = useContext(RouterContext);
  if (!router) {
    throw new Error('Routes must be used within a BrowserRouter');
  }

  const { location, setParams } = router;
  const pathname = location.pathname;

  const matchResult = useMemo(() => {
    const result = { element: null, params: {} };

    Children.forEach(children, (child) => {
      if (result.element || !isValidElement(child)) {
        return;
      }

      const { path, element } = child.props;
      const match = matchPath(path, pathname);
      if (match) {
        result.element = element ?? null;
        result.params = match.params;
      }
    });

    return result;
  }, [children, pathname]);

  const { element, params } = matchResult;

  useEffect(() => {
    setParams(params);
  }, [params, setParams]);

  if (!element) {
    return null;
  }

  return createElement(ParamsContext.Provider, { value: params }, element);
}

export function Route() {
  return null;
}

export function Navigate({ to, replace = false }) {
  const navigate = useNavigate();
  useEffect(() => {
    navigate(to, { replace });
  }, [navigate, replace, to]);
  return null;
}

export function useNavigate() {
  const router = useContext(RouterContext);
  if (!router) {
    throw new Error('useNavigate must be used within a BrowserRouter');
  }
  return router.navigate;
}

export function useParams() {
  return useContext(ParamsContext) || {};
}

export function useLocation() {
  const router = useContext(RouterContext);
  if (!router) {
    throw new Error('useLocation must be used within a BrowserRouter');
  }
  return router.location;
}

export default {
  BrowserRouter,
  MemoryRouter,
  Routes,
  Route,
  Navigate,
  useNavigate,
  useParams,
  useLocation,
};
