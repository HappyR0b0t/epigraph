import React, { useState } from 'react'

function App() {
    const [formData, setFormData] = useState({
        topic: '',
        author: '',
        lang: 'en',
        type: 'any'
    })
    const [quote, setQuote] = useState(null)
    const [loading, setLoading] = useState(false)
    const [error, setError] = useState(null)

    const handleChange = (e) => {
        const { name, value } = e.target
        setFormData(prev => ({ ...prev, [name]: value }))
    }

    const fetchQuote = async () => {
        setLoading(true)
        setError(null)
        setQuote(null)

        try {
            // Build query string
            const params = new URLSearchParams()
            if (formData.topic) params.append('topic', formData.topic)
            if (formData.author) params.append('author', formData.author)
            if (formData.lang) params.append('lang', formData.lang)
            if (formData.type && formData.type !== 'any') params.append('type', formData.type)

            // In production/docker-compose, this will be proxied or direct
            const response = await fetch(`http://localhost:8081/quote?${params.toString()}`)

            if (!response.ok) {
                const text = await response.text()
                throw new Error(text || 'Failed to fetch quote')
            }

            const data = await response.json()
            setQuote(data)
        } catch (err) {
            console.error(err)
            setError(err.message)
        } finally {
            setLoading(false)
        }
    }

    return (
        <div className="container">
            <h1>Bibliomancy</h1>

            <div className="controls">
                <div className="input-group">
                    <label htmlFor="topic">Topic</label>
                    <input
                        type="text"
                        id="topic"
                        name="topic"
                        value={formData.topic}
                        onChange={handleChange}
                        placeholder="e.g. Love, Time, Death"
                    />
                </div>

                <div className="input-group">
                    <label htmlFor="author">Author</label>
                    <input
                        type="text"
                        id="author"
                        name="author"
                        value={formData.author}
                        onChange={handleChange}
                        placeholder="e.g. Austen, Dickens"
                    />
                </div>

                <div className="input-group">
                    <label htmlFor="lang">Language</label>
                    <select id="lang" name="lang" value={formData.lang} onChange={handleChange}>
                        <option value="en">English</option>
                        <option value="fr">French</option>
                        <option value="de">German</option>
                        <option value="es">Spanish</option>
                    </select>
                </div>

                <div className="input-group">
                    <label htmlFor="type">Quote Type</label>
                    <select id="type" name="type" value={formData.type} onChange={handleChange}>
                        <option value="any">Any</option>
                        <option value="dialogue">Dialogue</option>
                        <option value="reflection">Reflection</option>
                        <option value="description">Description</option>
                    </select>
                </div>
            </div>

            <button onClick={fetchQuote} disabled={loading}>
                {loading ? <><span className="loader"></span>Divining...</> : 'Consult the Library'}
            </button>

            {error && (
                <div className="error-msg">
                    <p>The spirits were silent: {error}</p>
                </div>
            )}

            {quote && (
                <div className="quote-display">
                    <p className="quote-text">“{quote.quote}”</p>
                    <div className="quote-meta">
                        From <span className="author">{quote.book}</span> by <span className="author">{quote.author}</span>
                        {quote.year > 0 && <span> ({quote.year})</span>}
                    </div>
                </div>
            )}
        </div>
    )
}

export default App
