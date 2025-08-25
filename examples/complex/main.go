package main

import (
	"fmt"
	"net/http"
	"time"

	"github.com/goflash/compression"
	"github.com/goflash/flash/v2"
)

func main() {
	app := flash.New()

	// Global compression with brotli preference, gzip fallback
	app.Use(compression.Compress(compression.UnifiedConfig{
		Types: []compression.CompressionType{
			compression.BrotliCompression, // Prefer brotli (when available)
			compression.GzipCompression,   // Fallback to gzip
		},
		Level:   6,
		MinSize: 1024, // Only compress responses > 1KB
	}))

	// API routes with different compression strategies
	app.GET("/api/fast", func(c flash.Ctx) error {
		// Small response - won't be compressed due to MinSize
		return c.JSON(map[string]string{"status": "ok"})
	})

	app.GET("/api/data", func(c flash.Ctx) error {
		// Large response - will be compressed
		data := generateLargeJSON()
		return c.JSON(data)
	})

	app.GET("/api/max-compression", func(c flash.Ctx) error {
		// Route-specific high compression
		data := generateLargeJSON()
		return c.JSON(data)
	}, compression.Compress(compression.UnifiedConfig{
		Types:   []compression.CompressionType{compression.GzipCompression},
		Level:   9,   // Maximum compression
		MinSize: 512, // Lower threshold for this route
	}))

	// Static content with different compression settings
	app.GET("/static/css/*filepath", func(c flash.Ctx) error {
		css := generateCSS()
		_, err := c.Send(http.StatusOK, "text/css; charset=utf-8", []byte(css))
		return err
	}, compression.Compress(compression.UnifiedConfig{
		Types:   []compression.CompressionType{compression.GzipCompression},
		Level:   9,
		MinSize: 256,
	}))

	app.GET("/static/js/*filepath", func(c flash.Ctx) error {
		js := generateJS()
		_, err := c.Send(http.StatusOK, "application/javascript; charset=utf-8", []byte(js))
		return err
	}, compression.Compress(compression.UnifiedConfig{
		Types:   []compression.CompressionType{compression.GzipCompression},
		Level:   6,
		MinSize: 512,
	}))

	app.GET("/", func(c flash.Ctx) error {
		html := generateHTML()
		_, err := c.Send(http.StatusOK, "text/html; charset=utf-8", []byte(html))
		return err
	})

	// Individual compression middleware examples
	app.GET("/gzip-only", func(c flash.Ctx) error {
		return c.String(http.StatusOK, "This response uses gzip compression only")
	}, compression.Gzip(compression.CompressionConfig{Level: 6}))

	app.GET("/brotli-only", func(c flash.Ctx) error {
		return c.String(http.StatusOK, "This response uses brotli compression only")
	}, compression.Brotli(compression.CompressionConfig{Level: 11}))

	fmt.Println("New Compression Server starting on :8080")
	fmt.Println("Test with different Accept-Encoding headers:")
	fmt.Println("  curl -H 'Accept-Encoding: br, gzip' http://localhost:8080/api/data")
	fmt.Println("  curl -H 'Accept-Encoding: gzip' http://localhost:8080/api/data")
	fmt.Println("  curl -H 'Accept-Encoding: br' http://localhost:8080/api/data")
	fmt.Println("  curl http://localhost:8080/api/fast")
	fmt.Println("  curl -H 'Accept-Encoding: gzip' http://localhost:8080/static/css/main.css")
	fmt.Println("  curl -H 'Accept-Encoding: gzip' http://localhost:8080/gzip-only")
	fmt.Println("  curl -H 'Accept-Encoding: br' http://localhost:8080/brotli-only")

	http.ListenAndServe(":8080", app)
}

func generateLargeJSON() map[string]interface{} {
	items := make([]map[string]interface{}, 100)
	for i := 0; i < 100; i++ {
		items[i] = map[string]interface{}{
			"id":    i,
			"name":  fmt.Sprintf("Item %d", i),
			"value": fmt.Sprintf("Value for item %d with some additional text to make it larger", i),
			"tags":  []string{"tag1", "tag2", "tag3", "tag4", "tag5"},
			"meta": map[string]interface{}{
				"created": time.Now(),
				"updated": time.Now(),
				"status":  "active",
			},
		}
	}

	return map[string]interface{}{
		"message":   "Large dataset",
		"count":     len(items),
		"items":     items,
		"timestamp": time.Now(),
		"version":   "1.0.0",
	}
}

func generateCSS() string {
	return `
/* Large CSS file for demonstration */
body {
    font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, "Helvetica Neue", Arial, sans-serif;
    line-height: 1.6;
    color: #333;
    background-color: #f8f9fa;
    margin: 0;
    padding: 0;
}

.container {
    max-width: 1200px;
    margin: 0 auto;
    padding: 0 15px;
}

.header {
    background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
    color: white;
    padding: 2rem 0;
    text-align: center;
}

.nav {
    background-color: #fff;
    box-shadow: 0 2px 4px rgba(0,0,0,0.1);
    padding: 1rem 0;
}

.nav ul {
    list-style: none;
    margin: 0;
    padding: 0;
    display: flex;
    justify-content: center;
    gap: 2rem;
}

.nav a {
    text-decoration: none;
    color: #333;
    font-weight: 500;
    transition: color 0.3s ease;
}

.nav a:hover {
    color: #667eea;
}

.main {
    padding: 3rem 0;
}

.card {
    background: white;
    border-radius: 8px;
    box-shadow: 0 2px 4px rgba(0,0,0,0.1);
    padding: 2rem;
    margin-bottom: 2rem;
    transition: transform 0.3s ease, box-shadow 0.3s ease;
}

.card:hover {
    transform: translateY(-2px);
    box-shadow: 0 4px 8px rgba(0,0,0,0.15);
}

.button {
    background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
    color: white;
    border: none;
    padding: 0.75rem 1.5rem;
    border-radius: 4px;
    cursor: pointer;
    font-size: 1rem;
    font-weight: 500;
    transition: transform 0.2s ease;
}

.button:hover {
    transform: translateY(-1px);
}

.footer {
    background-color: #333;
    color: white;
    text-align: center;
    padding: 2rem 0;
    margin-top: 3rem;
}

/* Responsive design */
@media (max-width: 768px) {
    .nav ul {
        flex-direction: column;
        gap: 1rem;
    }
    
    .container {
        padding: 0 10px;
    }
    
    .card {
        padding: 1.5rem;
    }
}

/* Animation classes */
.fade-in {
    animation: fadeIn 0.5s ease-in;
}

@keyframes fadeIn {
    from { opacity: 0; transform: translateY(20px); }
    to { opacity: 1; transform: translateY(0); }
}

.slide-in {
    animation: slideIn 0.3s ease-out;
}

@keyframes slideIn {
    from { transform: translateX(-100%); }
    to { transform: translateX(0); }
}

/* Utility classes */
.text-center { text-align: center; }
.text-left { text-align: left; }
.text-right { text-align: right; }

.mt-1 { margin-top: 0.25rem; }
.mt-2 { margin-top: 0.5rem; }
.mt-3 { margin-top: 1rem; }
.mt-4 { margin-top: 1.5rem; }
.mt-5 { margin-top: 3rem; }

.mb-1 { margin-bottom: 0.25rem; }
.mb-2 { margin-bottom: 0.5rem; }
.mb-3 { margin-bottom: 1rem; }
.mb-4 { margin-bottom: 1.5rem; }
.mb-5 { margin-bottom: 3rem; }

.p-1 { padding: 0.25rem; }
.p-2 { padding: 0.5rem; }
.p-3 { padding: 1rem; }
.p-4 { padding: 1.5rem; }
.p-5 { padding: 3rem; }
`
}

func generateJS() string {
	return `
// Large JavaScript file for demonstration
(function() {
    'use strict';
    
    // Utility functions
    function debounce(func, wait) {
        let timeout;
        return function executedFunction(...args) {
            const later = () => {
                clearTimeout(timeout);
                func(...args);
            };
            clearTimeout(timeout);
            timeout = setTimeout(later, wait);
        };
    }
    
    function throttle(func, limit) {
        let inThrottle;
        return function() {
            const args = arguments;
            const context = this;
            if (!inThrottle) {
                func.apply(context, args);
                inThrottle = true;
                setTimeout(() => inThrottle = false, limit);
            }
        }
    }
    
    // DOM manipulation utilities
    const DOM = {
        ready: function(fn) {
            if (document.readyState !== 'loading') {
                fn();
            } else {
                document.addEventListener('DOMContentLoaded', fn);
            }
        },
        
        on: function(element, event, handler) {
            element.addEventListener(event, handler);
        },
        
        off: function(element, event, handler) {
            element.removeEventListener(event, handler);
        },
        
        find: function(selector) {
            return document.querySelector(selector);
        },
        
        findAll: function(selector) {
            return document.querySelectorAll(selector);
        },
        
        addClass: function(element, className) {
            element.classList.add(className);
        },
        
        removeClass: function(element, className) {
            element.classList.remove(className);
        },
        
        toggleClass: function(element, className) {
            element.classList.toggle(className);
        },
        
        hasClass: function(element, className) {
            return element.classList.contains(className);
        }
    };
    
    // AJAX utilities
    const Ajax = {
        get: function(url, options = {}) {
            return this.request(url, { method: 'GET', ...options });
        },
        
        post: function(url, data, options = {}) {
            return this.request(url, { method: 'POST', body: JSON.stringify(data), ...options });
        },
        
        put: function(url, data, options = {}) {
            return this.request(url, { method: 'PUT', body: JSON.stringify(data), ...options });
        },
        
        delete: function(url, options = {}) {
            return this.request(url, { method: 'DELETE', ...options });
        },
        
        request: function(url, options = {}) {
            const defaults = {
                headers: {
                    'Content-Type': 'application/json'
                }
            };
            
            const config = { ...defaults, ...options };
            
            return fetch(url, config)
                .then(response => {
                    if (!response.ok) {
                        throw new Error('Network response was not ok');
                    }
                    return response.json();
                });
        }
    };
    
    // Animation utilities
    const Animation = {
        fadeIn: function(element, duration = 300) {
            element.style.opacity = '0';
            element.style.display = 'block';
            
            let start = null;
            function animate(timestamp) {
                if (!start) start = timestamp;
                const progress = timestamp - start;
                const opacity = Math.min(progress / duration, 1);
                
                element.style.opacity = opacity;
                
                if (progress < duration) {
                    requestAnimationFrame(animate);
                }
            }
            requestAnimationFrame(animate);
        },
        
        fadeOut: function(element, duration = 300) {
            let start = null;
            function animate(timestamp) {
                if (!start) start = timestamp;
                const progress = timestamp - start;
                const opacity = Math.max(1 - progress / duration, 0);
                
                element.style.opacity = opacity;
                
                if (progress < duration) {
                    requestAnimationFrame(animate);
                } else {
                    element.style.display = 'none';
                }
            }
            requestAnimationFrame(animate);
        },
        
        slideDown: function(element, duration = 300) {
            element.style.height = 'auto';
            const height = element.offsetHeight;
            element.style.height = '0px';
            element.style.overflow = 'hidden';
            element.style.display = 'block';
            
            let start = null;
            function animate(timestamp) {
                if (!start) start = timestamp;
                const progress = timestamp - start;
                const currentHeight = Math.min((progress / duration) * height, height);
                
                element.style.height = currentHeight + 'px';
                
                if (progress < duration) {
                    requestAnimationFrame(animate);
                } else {
                    element.style.height = 'auto';
                    element.style.overflow = '';
                }
            }
            requestAnimationFrame(animate);
        },
        
        slideUp: function(element, duration = 300) {
            const height = element.offsetHeight;
            element.style.height = height + 'px';
            element.style.overflow = 'hidden';
            
            let start = null;
            function animate(timestamp) {
                if (!start) start = timestamp;
                const progress = timestamp - start;
                const currentHeight = Math.max(height - (progress / duration) * height, 0);
                
                element.style.height = currentHeight + 'px';
                
                if (progress < duration) {
                    requestAnimationFrame(animate);
                } else {
                    element.style.display = 'none';
                    element.style.height = 'auto';
                    element.style.overflow = '';
                }
            }
            requestAnimationFrame(animate);
        }
    };
    
    // Form validation utilities
    const Validation = {
        isEmail: function(email) {
            const re = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
            return re.test(email);
        },
        
        isPhone: function(phone) {
            const re = /^[\+]?[1-9][\d]{0,15}$/;
            return re.test(phone.replace(/[\s\-\(\)]/g, ''));
        },
        
        isURL: function(url) {
            try {
                new URL(url);
                return true;
            } catch {
                return false;
            }
        },
        
        isRequired: function(value) {
            return value !== null && value !== undefined && value.toString().trim() !== '';
        },
        
        minLength: function(value, min) {
            return value && value.length >= min;
        },
        
        maxLength: function(value, max) {
            return value && value.length <= max;
        },
        
        validateForm: function(form) {
            const errors = {};
            const inputs = form.querySelectorAll('input, textarea, select');
            
            inputs.forEach(input => {
                const value = input.value;
                const rules = input.dataset.validation ? input.dataset.validation.split(' ') : [];
                
                rules.forEach(rule => {
                    const [ruleName, ruleValue] = rule.split(':');
                    
                    let isValid = true;
                    switch(ruleName) {
                        case 'required':
                            isValid = this.isRequired(value);
                            break;
                        case 'email':
                            isValid = this.isEmail(value);
                            break;
                        case 'phone':
                            isValid = this.isPhone(value);
                            break;
                        case 'url':
                            isValid = this.isURL(value);
                            break;
                        case 'minLength':
                            isValid = this.minLength(value, parseInt(ruleValue));
                            break;
                        case 'maxLength':
                            isValid = this.maxLength(value, parseInt(ruleValue));
                            break;
                    }
                    
                    if (!isValid) {
                        if (!errors[input.name]) {
                            errors[input.name] = [];
                        }
                        errors[input.name].push(ruleName);
                    }
                });
            });
            
            return errors;
        }
    };
    
    // Local storage utilities
    const Storage = {
        set: function(key, value) {
            try {
                localStorage.setItem(key, JSON.stringify(value));
                return true;
            } catch (e) {
                console.error('Error saving to localStorage:', e);
                return false;
            }
        },
        
        get: function(key, defaultValue = null) {
            try {
                const item = localStorage.getItem(key);
                return item ? JSON.parse(item) : defaultValue;
            } catch (e) {
                console.error('Error reading from localStorage:', e);
                return defaultValue;
            }
        },
        
        remove: function(key) {
            try {
                localStorage.removeItem(key);
                return true;
            } catch (e) {
                console.error('Error removing from localStorage:', e);
                return false;
            }
        },
        
        clear: function() {
            try {
                localStorage.clear();
                return true;
            } catch (e) {
                console.error('Error clearing localStorage:', e);
                return false;
            }
        }
    };
    
    // Expose utilities globally
    window.DOM = DOM;
    window.Ajax = Ajax;
    window.Animation = Animation;
    window.Validation = Validation;
    window.Storage = Storage;
    
    // Initialize when DOM is ready
    DOM.ready(function() {
        console.log('Application initialized');
        
        // Add some interactive features
        const cards = DOM.findAll('.card');
        cards.forEach(card => {
            DOM.on(card, 'click', function() {
                DOM.toggleClass(this, 'active');
            });
        });
        
        // Add smooth scrolling for anchor links
        const anchorLinks = DOM.findAll('a[href^="#"]');
        anchorLinks.forEach(link => {
            DOM.on(link, 'click', function(e) {
                e.preventDefault();
                const target = DOM.find(this.getAttribute('href'));
                if (target) {
                    target.scrollIntoView({ behavior: 'smooth' });
                }
            });
        });
    });
    
})();
`
}

func generateHTML() string {
	return `
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>New Compression Demo</title>
    <link rel="stylesheet" href="/static/css/main.css">
</head>
<body>
    <header class="header">
        <div class="container">
            <h1>New Compression Package Demo</h1>
            <p>This page demonstrates the new compression package with gzip and brotli support</p>
        </div>
    </header>
    
    <nav class="nav">
        <div class="container">
            <ul>
                <li><a href="#api">API Endpoints</a></li>
                <li><a href="#static">Static Content</a></li>
                <li><a href="#compression">Compression Info</a></li>
            </ul>
        </div>
    </nav>
    
    <main class="main">
        <div class="container">
            <section id="api" class="card">
                <h2>API Endpoints</h2>
                <p>Test these endpoints with different Accept-Encoding headers:</p>
                <ul>
                    <li><code>/api/fast</code> - Small response (won't be compressed due to MinSize)</li>
                    <li><code>/api/data</code> - Large JSON response (will be compressed)</li>
                    <li><code>/api/max-compression</code> - Maximum compression level</li>
                    <li><code>/gzip-only</code> - Gzip compression only</li>
                    <li><code>/brotli-only</code> - Brotli compression only</li>
                </ul>
                <button class="button" onclick="testAPI()">Test API</button>
            </section>
            
            <section id="static" class="card">
                <h2>Static Content</h2>
                <p>Static files with optimized compression settings:</p>
                <ul>
                    <li><code>/static/css/main.css</code> - CSS with high compression</li>
                    <li><code>/static/js/app.js</code> - JavaScript with balanced compression</li>
                </ul>
            </section>
            
            <section id="compression" class="card">
                <h2>Compression Information</h2>
                <p>This server supports:</p>
                <ul>
                    <li><strong>Gzip</strong> - Standard compression (stdlib)</li>
                    <li><strong>Brotli</strong> - Modern compression (andybalholm/brotli)</li>
                </ul>
                <p>Compression is automatically applied based on:</p>
                <ul>
                    <li>Client Accept-Encoding header</li>
                    <li>Response size (minimum threshold)</li>
                    <li>Content type and route configuration</li>
                </ul>
                <p><strong>New Features:</strong></p>
                <ul>
                    <li>Shared compression infrastructure</li>
                    <li>Individual middleware functions (Gzip, Brotli)</li>
                    <li>Unified compression with fallback</li>
                    <li>Extensible for future compression types</li>
                </ul>
            </section>
        </div>
    </main>
    
    <footer class="footer">
        <div class="container">
            <p>&copy; 2024 New Compression Demo. Built with GoFlash.</p>
        </div>
    </footer>
    
    <script src="/static/js/app.js"></script>
    <script>
        function testAPI() {
            Ajax.get('/api/data')
                .then(data => {
                    console.log('API Response:', data);
                    alert('API test successful! Check console for details.');
                })
                .catch(error => {
                    console.error('API Error:', error);
                    alert('API test failed! Check console for details.');
                });
        }
    </script>
</body>
</html>
`
}
